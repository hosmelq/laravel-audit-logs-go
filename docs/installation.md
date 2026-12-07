---
description: "Install the module, register the package, and create the audit log table."
title: "Installation"
weight: 2
---

## Requirements

Laravel Audit Logs Go requires Go 1.27 or later and Laravel Go 0.3.

## Install the package

Add the module to your application:

```bash
go get github.com/hosmelq/laravel-audit-logs-go
```

The module's package is named `auditlog`. Add the package to the existing options in `bootstrap/app.go`:

```go
import (
	"github.com/hosmelq/laravel-audit-logs-go"
	laravel "go.laravel.com"
)

// In laravel.Options:
Packages: []laravel.Package{auditlog.New()},
```

Run the application migrations to create `audit_logs`. To use another table or connection, configure [storage](configuration#storage) first.

```bash
laravel migrate
```

Handlers, jobs, and commands retrieve the service with `auditlog.From(ctx)`. It panics if the application has not registered the package.

## Versioning

Releases stay at 0.x while Laravel Go is at 0.x. Until the framework reaches 1.0, its minor releases may break its API and its patch releases never do, so each Laravel Go minor gets a new minor of this package.

## Next steps

Review the [configuration](configuration), then [record your first audit log](basic-usage/recording-audit-logs).
