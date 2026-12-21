"""Run the custom installer in an isolated Linux filesystem fixture as the test user."""
import fcntl
from hashlib import sha256
import os
from pathlib import Path
import platform
import re
import subprocess
from tempfile import TemporaryDirectory
import unittest

repo = Path(__file__).resolve().parents[1]
arch = {"x86_64": "amd64", "aarch64": "arm64"}.get(platform.machine())
uid, gid = os.getuid(), os.getgid()


def digest(data):
    return sha256(data).hexdigest()


# Rebase absolute host paths and ownership in the fixture, never in the installed script.
script = (repo / "packaging/install-custom.sh").read_text()
script = re.sub(r"/(usr|etc|opt|proc|var)\b", r"./\1", script.replace(" / ", " ./ "))
script = script.replace("PATH=./usr/sbin:./usr/bin:", "PATH=/usr/sbin:/usr/bin:")
script = script.replace("EUID == 0", f"EUID == {uid}")
script = script.replace('stat -c %u "$path") == 0', f'stat -c %u "$path") == {uid}')
script = script.replace("0:0:", f"{uid}:{gid}:").replace("chown 0:0", f"chown {uid}:{gid}")
script = script.replace("-o root -g root", f"-o {uid} -g {gid}")
script = """
dpkg() { echo "$ARCH"; return "$DPKG_STATUS"; }
mv() {
    command mv "$@"
    if [[ ${!#} == "$INTERRUPT" ]]; then exit 19; fi
}
""" + script


@unittest.skipUnless(arch, "requires a supported Linux CPU")
class CustomInstall(unittest.TestCase):
    @classmethod
    def setUpClass(cls):
        with TemporaryDirectory() as build:
            binary = Path(build) / "ops-root"
            subprocess.run(["go", "build", "-mod=readonly", "-o", binary, "-ldflags",
                            "-X github.com/PipalAI/root/internal/paths.Command=ops-root", "./machines/dev"],
                           cwd=repo / "examples/personal", check=True,
                           env=dict(os.environ, CGO_ENABLED="0", GOWORK="off", GOPROXY="off"))
            cls.first = binary.read_bytes()
            cls.second = cls.first + b"second"
            cls.third = cls.first + b"third"

    def setUp(self):
        work = TemporaryDirectory()
        self.addCleanup(work.cleanup)
        self.host = Path(work.name)
        for path in ("etc", "proc/1", "opt", "usr/local/bin", "var/lib"):
            (self.host / path).mkdir(parents=True)
        for path in self.host.rglob("*"):
            path.chmod(0o755)
        (self.host / "etc/os-release").write_text('ID=ubuntu\nVERSION_ID="26.04"\n')
        (self.host / "proc/1/comm").write_text("systemd\n")
        self.bin = self.host / "usr/local/bin"
        self.target = self.bin / "ops-root"
        self.backup = self.bin / "ops-root.previous"
        self.receipt = self.bin / ".ops-root.pipal-root.sha256"

    def install(self, data=b"", *, name="ops-root", expected=None, code=0, machine=arch,
                experimental=None, interrupt=None, dpkg_status=0):
        args = [name, digest(data) if expected is None else expected]
        if experimental is None:
            experimental = machine == "arm64"
        if experimental:
            args.append("--allow-experimental-platform")
        stop = "./" + str(interrupt.relative_to(self.host)) if interrupt else ""
        result = subprocess.run(["/bin/bash", "-c", script, "install-custom.sh", *args], cwd=self.host,
                                env={"ARCH": machine, "INTERRUPT": stop, "DPKG_STATUS": str(dpkg_status)}, input=data,
                                capture_output=True, timeout=10)
        self.assertEqual(result.returncode, code, result.stderr)
        if code == 0:
            self.assertIn(b"Pipal Root ", result.stdout)
            self.assertIn(b"workspace", result.stdout)
        self.assertFalse(list(self.bin.glob(".pipal-root.????????")))

    def check(self, active, backup=None):
        self.assertEqual(self.target.read_bytes(), active)
        self.assertEqual(self.target.stat().st_mode & 0o7777, 0o755)
        self.assertEqual(self.receipt.stat().st_mode & 0o7777, 0o600)
        self.assertEqual(self.receipt.read_text(), f"{digest(active)} {digest(backup) if backup else ''}\n")
        if backup is None:
            self.assertFalse(self.backup.exists())
        else:
            self.assertEqual(self.backup.read_bytes(), backup)
            self.assertEqual(self.backup.stat().st_mode & 0o7777, 0o600)

    def test_install_update_replay_and_return_to_previous_build(self):
        self.install(self.first)
        self.check(self.first)
        self.install(self.second)
        self.check(self.second, self.first)
        before = {f: f.stat().st_ino for f in self.bin.iterdir()}
        self.install(self.second)
        self.assertEqual({f: f.stat().st_ino for f in self.bin.iterdir()}, before)
        self.install(self.backup.read_bytes(), expected=digest(self.first))
        self.check(self.first, self.second)

    def test_interrupted_publication(self):
        self.install(self.first, interrupt=self.receipt, code=19)
        self.assertFalse(self.target.exists())
        self.install(self.second, code=1)
        self.install(self.first)
        self.check(self.first)
        self.install(self.second, interrupt=self.backup, code=19)
        self.assertEqual(self.target.read_bytes(), self.first)
        self.install(self.second, interrupt=self.receipt, code=19)
        self.assertEqual(self.target.read_bytes(), self.first)
        self.install(self.third, code=1)
        self.install(self.second)
        self.check(self.second, self.first)
        self.install(self.third, interrupt=self.target, code=19)
        self.install(self.third)
        self.check(self.third, self.second)

    def test_retry_when_an_older_installer_published_the_command_first(self):
        self.install(self.first)
        old = self.receipt.read_bytes()
        self.install(self.second)
        self.receipt.write_bytes(old)
        self.install(self.third, code=1)
        self.install(self.second)
        self.check(self.second, self.first)

    def test_refuse_bad_input_before_replacement(self):
        self.install(self.first)
        self.install(b"truncated", expected=digest(self.second), code=1)
        self.install(b"#!/bin/sh\nexit 0\n", code=3)
        self.install(Path("/usr/bin/false").read_bytes(), code=1)
        self.install(Path("/usr/bin/true").read_bytes(), code=1)
        self.install(self.second, machine="arm64" if arch == "amd64" else "amd64", code=3)
        self.check(self.first)

    def test_invalid_names_and_platform(self):
        for name in ("-option", "../other", "X", "a" * 64, "fd", "mise", "gh", "hc", "tree-sitter", "codex"):
            self.install(name=name, code=2)
        self.install(expected="0" * 63, code=2)
        self.install(name="ls", code=1)
        self.install(machine="arm64", experimental=False, code=3)
        self.install(machine="other", code=3)
        self.install(machine="amd64", dpkg_status=1, code=3)
        (self.host / "proc/1/comm").write_text("other\n")
        self.install(code=3)
        (self.host / "proc/1/comm").write_text("systemd\n")
        for release in ('ID=ubuntu\nVERSION_ID="24.04"', 'ID=debian\nVERSION_ID=13',
                        'ID=other\nID=ubuntu\nVERSION_ID=26.04',
                        'ID=ubuntu\nVERSION_ID=26.04\nVERSION_ID=13'):
            (self.host / "etc/os-release").write_text(release + "\n")
            self.install(code=3)
        self.assertFalse(list(self.bin.iterdir()))

    def test_refuse_unmanaged_and_unsafe_paths(self):
        stock = self.bin / "pipal-root"
        stock.symlink_to("/opt/pipal-root/current/bin/pipal-root")
        self.install(name="pipal-root", code=1)
        self.assertTrue(stock.is_symlink())
        self.target.write_bytes(self.first)
        self.target.chmod(0o755)
        self.install(self.first, code=1)
        self.target.unlink()
        self.bin.chmod(0o775)
        self.install(code=1)
        self.bin.chmod(0o755)
        for path in (self.target, self.receipt, self.backup):
            path.symlink_to("missing")
            self.install(code=1)
            self.assertTrue(path.is_symlink())
            path.unlink()

    def test_refuse_changed_files_and_corrupt_receipts(self):
        self.install(self.first)
        self.install(self.second)
        for path in (self.target, self.backup, self.receipt):
            original = path.read_bytes()
            os.link(path, self.host / "link")
            self.install(code=1)
            (self.host / "link").unlink()
            mode = path.stat().st_mode
            path.chmod(0o666)
            self.install(code=1)
            path.chmod(mode)
            for data in (b"invalid", original + b"\n", original + b"\x00"):
                path.write_bytes(data)
                self.install(self.third, code=1)
                self.assertEqual(path.read_bytes(), data)
            path.write_bytes(original)
        self.check(self.second, self.first)

    def test_locks(self):
        state = self.host / "var/lib/pipal-root"
        state.mkdir(mode=0o755)
        lock = state / "lock"
        os.mkfifo(lock, mode=0o600)
        self.install(code=1)
        lock.unlink()
        lock.touch(mode=0o600)
        for path in (self.host / "opt", self.bin, lock):
            fd = os.open(path, os.O_RDONLY)
            try:
                fcntl.flock(fd, fcntl.LOCK_EX)
                self.install(code=4)
            finally:
                os.close(fd)
        self.install(self.first)


if __name__ == "__main__":
    unittest.main()
