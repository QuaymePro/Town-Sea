# REEDS — Search & Discovery Architecture

## Source of truth

PostgreSQL remains authoritative.

Search is derived.

```text
canonical data
 -> change/event
 -> background job
 -> search projection
```

## Requirements

Support:

- Monaco-specific luxury attributes
- compound filtering
- sorting
- pagination
- map-based discovery
- clustering/unclustering
- dense pin scenarios

## Replaceability

The search engine/provider is intentionally not permanently locked by the architecture.

The application should interact through a search boundary so the implementation can evolve.

## Consistency

Search may be eventually consistent with canonical PostgreSQL state.

Important business mutations must not rely on a search index being authoritative.

## Performance

Search performance must be measured against realistic datasets, including 50+ dense map pins and compound luxury filters from the product success criteria.
