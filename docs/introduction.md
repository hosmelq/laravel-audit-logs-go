---
description: "Track domain actions, the actors responsible, and the resources affected."
title: "Introduction"
weight: 1
---

Laravel Audit Logs Go records structured audit events from [Laravel Go](https://laravel.com/go). Each event captures who performed an action, what it affected, and when it happened. For example, a document sharing event can identify the member who shared it, the document, and each recipient. A tenant, bucket, and source let applications group events for an activity feed or an investigation.

[Install the package](installation), [record an event](basic-usage/recording-audit-logs), and [query the stored logs](advanced-usage/querying-audit-logs).
