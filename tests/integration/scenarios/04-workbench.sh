#!/usr/bin/env bash
# shellcheck source=tests/integration/guest/common.sh
source "$(dirname -- "$0")/../guest/common.sh"

for pkg in git curl ca-certificates jq unzip ripgrep fd-find fzf neovim gcc g++ make; do
    [[ $(dpkg-query -W -f='${db:Status-Status}' "$pkg") == installed ]]
done
[[ -L /usr/local/bin/fd && $(readlink /usr/local/bin/fd) == /usr/bin/fdfind ]]
dpkg-query -W -f='${binary:Package}\t${db:Status-Status}\n' | awk '$2 == "installed" {print $1}' | sort >"$work/installed-after"
[[ -z $(comm -23 "$work/installed-before" "$work/installed-after") ]]
while read -r launcher folder; do
    link=/usr/local/bin/$launcher
    dir=/opt/pipal-root/$folder
    [[ -L $link && $(stat -c '%u:%g' "$link") == 0:0 && -d $dir && ! -L $dir ]]
    real=$(realpath -e "$link")
    [[ $real == "$dir/"* && -f $real && -x $real && $(stat -c '%u:%g' "$real") == 0:0 ]]
    [[ -z $(find "$dir" ! -type l \( ! -uid 0 -o -perm /022 \) -print -quit) ]]
done <<'TOOLS'
mise mise-2026.12.6
tree-sitter tree-sitter-0.27.2
gh gh-2.106.1
hc herdr-core-0.1.23
codex codex-0.175.0
TOOLS
as_dev "$guest/../check" workbench
# Hash the seeded tree as its owner, using an unrelated temporary index and object store.
tree=$(as_dev bash -ceu '
    cd /home/dev/.config/nvim
    t=$(mktemp -d)
    trap '\''rm -rf -- "$t"'\'' EXIT
    export GIT_CONFIG_GLOBAL=/dev/null GIT_CONFIG_NOSYSTEM=1
    git init -q --bare "$t"
    export GIT_DIR="$t" GIT_WORK_TREE="$PWD"
    git add --force --all -- .
    [[ $(git ls-files | wc -l) == 11 ]]
    git write-tree
')
[[ $tree == 40894316c01237389aab089ca65cd8ec1b27500b ]]
