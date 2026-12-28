# CHAFF

## Status
This project is in early development, not usable yet and the below features are not fully developed yet. Treat this README as a "plan" rather than a feature-list.

## What it is
Chaff is a detection-tuning tool that reveals why rules trigger on benign logs and suggests exclusions, removing the time-sink to correlate manually in the SIEM. Chaff doesn't use ML or LLMs. Instead, it uses counting, grouping, and pattern matching. No data leaves the environment, no third-party lookups.

## Commands
chaff replay sigma: Sigma rules against benign logs
chaff replay yara: YARA rules against benign files
chaff alerts: This follows a chain, from SIEM alert export --> finding noisy rules.

Everything is shared, since both modes produce the same internal "hits".

## Field profiles
These are known field names per source, that are auto-detected and can be forced with a flag. Including:

Splunk, Microsoft Sentinel, Elastic (ECS), raw Sysmon/Windows Event JSON
Planned later: Google SecOps (UDM)

Profiles can also map field names from Sigma to the log's field names.

## Clustering
Every profile will define default cluster keys (e.g. image + parent + signer for process events), they are overridable in the config.

Values are conservatively normalized everywhere, and the report shows all raw values for clarity.

## Known-software labeling
Sources: NSRL hash-set (pointing chaff at it), signer checks, and the community pattern file. The CPF is built-in, user override is supported. (PRs welcome)

Patterns can also be single values or "lineage chains" (svchost --> TiWorker).

"Known software" does not mean it's "safe". For clarity purposes, chaff labels known-software such as outlook, chrome, firefox, etc., to aid in report metrics and tuning recommendations.

## Per-rule metrics
Concentration, in the format of "value/cluster X is in N% of hits", and known-software coverage, in the format of "N% of hits link to known software".

Coverage includes a warning regarding rules that target known software, since metrics can appear misleading. This can be turned off by a rule annotation or changing the config.

## Filter suggestions
Every cluster gets ranked by concentration, with full suggestions for the big ones, and the small tail in a collapsed table.

Sigma uses "filter_*" with block + updated condition.
YARA uses "and not" condition additions.

Filters for unknown clusters are marked as unverified, nothing ever gets applied automatically.

## Output and CI
From one result struct, Markdown and JSON files are created.
Output gets sorted so reports diff cleanly.
Global FP (False Positive) budget is allocated for every rule and a per-rule budget can be modified in config.
Exit codes: 0 is clean, 1 is over budget, 2 is error.

Config and pattern files are written in YAML.
