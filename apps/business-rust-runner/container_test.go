package main

import (
	"testing"

	helpers "github.com/heavybullets8/containers/tests"
)

const defaultImage = "ghcr.io/heavybullets8/business-rust-runner:rolling"

func TestRunnerContract(t *testing.T) {
	image := helpers.GetTestImage(defaultImage)
	helpers.RequireCommandSucceeds(
		t,
		image,
		nil,
		"/bin/sh",
		"-ec",
		`test "$(id -u)" = 1001
test "$(id -g)" = 1001
test -x /home/runner/run.sh
test -d /home/runner/externals
mkdir -p "$HOME/.docker"
touch "$HOME/.docker/config.json"
test "$(docker --version | sed -E 's/^Docker version ([0-9]+).*/\1/')" -ge 27
docker buildx version
gh --version
jq --version
git --version
zstd --version
rustc --version | grep -F 'rustc 1.99.0 '
cargo clippy --version
cargo fmt --version
cargo nextest --version
/usr/lib/postgresql/19/bin/initdb --version
/usr/lib/postgresql/19/bin/psql --version
uv --version
python3.14 --version
uv venv --python 3.14 /tmp/venv
fc-list | grep -F Liberation
fc-list | grep -F Inter
fc-list | grep -F 'Noto Color Emoji'`,
	)
}

func TestRustProject(t *testing.T) {
	image := helpers.GetTestImage(defaultImage)
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/sh", "-ec", `
work=$(mktemp -d)
cargo new --lib "$work/hello"
cd "$work/hello"
cargo fmt --check
cargo clippy --all-targets -- -D warnings
cargo nextest run
`)
}

func TestBrowser(t *testing.T) {
	image := helpers.GetTestImage(defaultImage)
	helpers.RequireCommandSucceeds(t, image, nil, "/bin/sh", "-ec", `
"$CHROMIUM" --headless=new --no-sandbox --disable-dev-shm-usage --dump-dom 'data:text/html,<p id=out></p><script>out.textContent=6*7</script>' | grep -F '>42<'
`)
}
