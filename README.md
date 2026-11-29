# mailTroubleshootings

Small Go CLI to inspect SPF, DMARC, and DKIM DNS records.

## Install / build

```sh
go build -o mailcheck .
```

## Usage

```sh
# SPF + DMARC
./mailcheck -domain example.com

# Include DKIM selectors
./mailcheck -domain example.com -dkim-selector google -dkim-selector selector1

# Optional SPF include suggestion
./mailcheck -domain example.com -suggest-spf-include _spf.example.net

# JSON output
./mailcheck -domain example.com -dkim-selector google -json
```

## Flags

- `-domain` - domain to inspect (required)
- `-dkim-selector` - DKIM selector, repeatable or comma-separated
- `-suggest-spf-include` - optional SPF include to suggest if missing
- `-json` - output JSON
