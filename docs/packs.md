# Display packs · schema 1

Start with [the bilingual example](../examples/study-pack.json). A pack adds local display labels and categories to existing signal IDs. The native title, priority, rule and actions stay authoritative.

| Required key | Contract |
| --- | --- |
| `schema` | Integer 1 |
| `id` | Pack identifier beginning with `pack.`, up to 32 bytes |
| `revision` | Integer 1 through 999999 |
| `name`, `author` | Declared display metadata |
| `labels`, `categories` | 1–32 labels and 1–16 categories. Each entry has exactly `es` and `en` |
| `mappings` | 1–32 entries keyed by existing rule IDs. Each names one `label` and one `category` |

Use one UTF-8 JSON object up to 64 KiB. The only nested objects are the three dictionaries and their entries. Keys are case-sensitive and limited to 32 bytes. Display strings must be nonempty, trimmed and at most 96 UTF-8 bytes. Duplicates, arrays, nulls, unrecognized fields and trailing data are invalid.

## Migration

Keep the same ID for an update and increment the revision. Translate both locales before preview. Changes to a local label key require updating every mapping that uses it. Schema 1 is the initial format. Rebuild older experimental files from the example, transfer plain text only and review mappings individually. Unknown schema versions are rejected. Never downgrade by editing the schema number alone.

## Isolation

The suffix of a pack ID and all local dictionary keys begin with a lowercase ASCII letter and contain at most 27 lowercase letters, digits or hyphens. System namespaces are reserved. Dictionary keys cannot shadow rule IDs. The mapping keys must be exact built-in rule IDs. Every dictionary entry must be used, and every mapping must resolve inside the same pack.

Metadata and translations start with a letter or digit. The remaining text may contain letters, digits, combining marks, ordinary spaces, commas, apostrophes, parentheses and hyphens. Avoid command names as the first word. Paths, URLs, markup and templates are outside this format. A label can still be misleading. Treat all pack text as unverified.

The app treats the pack as inert text. No evaluation, file references, network requests, callbacks or changes to priorities are supported. Built-in review results, consent screens, Markdown and assistant requests use the original catalog.
