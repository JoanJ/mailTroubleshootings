# mailTroubleshootings

Small Go CLI to inspect email DNS records: SPF, DMARC, and DKIM.

## Build

```sh
go build -o mailcheck .
```

Cross-compile:

```sh
GOOS=linux GOARCH=amd64 go build -o mailcheck-linux-amd64 .
GOOS=windows GOARCH=amd64 go build -o mailcheck.exe .
GOOS=darwin GOARCH=arm64 go build -o mailcheck-darwin-arm64 .
```

## Usage

```sh
# SPF + DMARC
./mailcheck -domain example.com

# DKIM (repeatable or comma-separated selectors)
./mailcheck -domain example.com -dkim-selector google -dkim-selector selector1

# Optional SPF include suggestion
./mailcheck -domain example.com -suggest-spf-include _spf.example.net

# JSON output
./mailcheck -domain example.com -dkim-selector google -json
```

## Flags

| Flag | Description |
| --- | --- |
| `-domain` | Domain to inspect (required) |
| `-dkim-selector` | DKIM selector; repeatable or comma-separated |
| `-suggest-spf-include` | Suggest adding this SPF include if missing (e.g. `_spf.example.net`) |
| `-json` | Print JSON output |

## Notes

- SPF: looks up TXT records on `<domain>` containing `v=spf1`.
- DMARC: looks up TXT records on `_dmarc.<domain>` containing `v=DMARC1`.
- DKIM: looks up TXT records on `<selector>._domainkey.<domain>`.
- No provider-specific defaults; all selectors/includes are passed explicitly.
