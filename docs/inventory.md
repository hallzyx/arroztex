# Local inventory contract

ArrozTex reads a bounded subset of [CycloneDX JSON 1.5](https://cyclonedx.org/docs/1.5/json/) and [1.6](https://cyclonedx.org/docs/1.6/json/). It checks the header and required fields for this view. Full schema validation is outside its scope. No schemas, packages, URLs or external references are fetched.

- One UTF-8 JSON object up to 4 MiB, 32 containers deep, 200,000 tokens and 8,192 UTF-8 bytes per decoded string. Nulls, duplicate JSON keys and trailing data are rejected.
- At least one and at most 2,000 components. Read metadata.component first, then components, visiting nested components in source order. Their one-based local IDs are stable within the same input. Containment does not imply a dependency.
- Require a name and type. Preserve optional group, version and bom-ref. Limit each of these and each dependency reference to 256 UTF-8 bytes. Reject surrounding whitespace, control and format characters and the Unicode replacement character in those fields.
- At most 10,000 dependency records and 10,000 combined dependsOn and provides entries. Only dependsOn participates in the graph. Count omitted top-level services and provides entries separately. Other metadata such as licenses, evidence, package URLs and external references is ignored. Keep raw references inside Go.
- A missing or duplicate component reference leaves the node visible. Never infer an edge from a component name. Import failure returns no partial inventory.

## Reading the graph

Edges point from a component to its dependencies. Repeated directed edges count once. If either endpoint is duplicated, the edge is ambiguous. Otherwise an absent endpoint makes it unresolved. Both are omitted. Unknown sources count dependency records without a unique source, including empty ones, and can overlap edge warnings.

Clusters ignore edge direction and include singletons. An isolated node has no resolved incoming or outgoing edge. A cyclic group is a strongly connected component with multiple nodes or a self-loop. A self-loop counts as one edge. These counts describe the supplied declarations only. A missing edge is never proof that a component has no dependencies.

## Comparing inventories and saving counts

Use two local inputs or the two demos. A is the baseline, B the newer inventory. A case-sensitive tuple of type, group and name is one identity. A renamed component may appear as a removal and addition. This heuristic can conflate packages that share those fields. References, local IDs and array position never establish identity between documents.

Multiple candidates on either side count once as uncertain. Unique identities on one side are added or removed. For unique pairs, missing versions are uncertain. Otherwise, compare version strings exactly. No ordering, package verification or equivalence is inferred. Select any local ID to inspect the corresponding graph.

Preview counts before choosing a new TXT file. The backend rebuilds the summary from both session keys and checks the preview again after the dialog. The output contains static labels and counts only, including omissions. Counts may themselves describe a private project. Keep the file local until reviewed.
