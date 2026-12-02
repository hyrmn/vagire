# Vagire

A TCP-based echo client written in Go. It connects to an echo server ([RFC 862](https://www.rfc-editor.org/rfc/rfc862)), sends each line you type, and prints the server's reply. Built to work with [gecho](https://github.com/hyrmn/gecho), my Go-based TCP echo server — and with any other RFC 862 server, including PuTTY (Raw mode) on the other end.

## Build

Requires Go 1.27 or newer.

```sh
make build     # builds ./vagire
# or: go build .
```

## Run

```sh
./vagire              # connects to 127.0.0.1:7000
./vagire -p 7         # connects to 127.0.0.1:7
./vagire -r 192.168.1.10 -p 7000
```

| Flag | Default     | Description           |
| ---- | ----------- | --------------------- |
| `-r` | `127.0.0.1` | Remote IP to dial     |
| `-p` | `7000`      | Port to dial          |

Type a line and hit `<enter>` to send it; the echo comes back prefixed with `>`. Press `ctrl+c` to exit.

## Try it with gecho

```sh
# in one terminal, from the gecho repo
go run . -p 7000

# in another terminal, from this repo
./vagire -p 7000
```

## Installation

```sh
make install   # installs to GOPATH/bin
```

## Development

```sh
make test      # run tests
make check     # fmt + vet + test
```

## License

[The Unlicense](https://unlicense.org) — public domain. See [LICENSE](LICENSE).
