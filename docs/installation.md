# Installation

Cairn ships as a single static binary plus two Docker variants.

## From release archive

```sh
curl -L https://github.com/satishbabariya/cairn/releases/latest/download/cairn_*_linux_amd64.tar.gz | tar xz
sudo install -m 0755 cairn /usr/local/bin/
```

## From source

```sh
git clone https://github.com/satishbabariya/cairn
cd cairn
make build
./cairn --config /dev/null --mode personal --listen :8080 --data-dir ./data
```

## Docker

- `cairn:full` — Alpine, includes `git` and `ripgrep`. Use this for `gateway` and `repo` modes.
- `cairn:static` — distroless. Smaller, but archive download and search are unavailable.

## Systemd

`contrib/cairn.service` ships a hardened unit. Install to `/etc/systemd/system/cairn.service` and `systemctl enable --now cairn`.
