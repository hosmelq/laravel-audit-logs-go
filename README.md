# Laravel Audit Logs Go

Laravel Audit Logs Go records structured audit events with actors, targets, and request metadata
from Laravel Go.

```bash
go get github.com/hosmelq/laravel-audit-logs-go
```

Read the [full documentation](https://hosmelq.com/docs/laravel-audit-logs-go/v0.1/introduction/).

## Development

Install the tools with [mise](https://mise.jdx.dev), then run the test suite:

```bash
mise install
go test ./...
```

Set `DATABASE_URL` to run it against PostgreSQL, MySQL, or MariaDB instead of in-memory SQLite.

## Changelog

See [CHANGELOG.md](CHANGELOG.md) for a list of changes.

## Contributing

Pull requests are welcome. Please run the test suite before submitting changes.

## License

The MIT License (MIT). Please see [License File](LICENSE.md) for more information.
