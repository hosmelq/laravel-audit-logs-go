---
description: "Exclude or mask sensitive keys in event metadata, identity metadata, and attribute changes."
title: "Redacting Sensitive Data"
weight: 2
---

Set the keys to exclude or mask in the application environment. Both lists are empty by default.

```dotenv
AUDIT_LOG_REDACTION_EXCLUDE=password,token
AUDIT_LOG_REDACTION_MASK=email,phone
AUDIT_LOG_REDACTION_REPLACEMENT=[REDACTED]
```

When you call `Record`, the package removes excluded keys from the event metadata, actor metadata, and each target's metadata. Masked keys keep their names and receive the replacement string, which defaults to `[REDACTED]`. A key in both lists is removed. Missing keys stay absent. Redaction preserves the data you passed in and leaves previously stored rows unchanged.

Rules match top-level keys exactly and case-sensitively. An `email` rule leaves `Email` unchanged. Keep secrets out of identity IDs, types, names, and event descriptions because the rules apply only to metadata and changed attributes.

For [attribute changes](../basic-usage/recording-audit-logs#recording-attribute-changes), the same rules apply independently to `before` and `after`. If an email changed, both sides retain `email` even though their masked values are identical. An added email appears only in `after`. To hide a value inside a nested object or list, exclude or mask the whole attribute. If exclusion removes every changed attribute, the database stores `attribute_changes` as null.
