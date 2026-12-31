# openrouter-krm-extensions

Kubernetes kinds for the OpenRouter account configuration that OpenRouter's
own Terraform provider (`openrouterteam/openrouter`) manages through the
management API: API keys and BYOK provider credentials, workspaces, their
members and budgets, guardrails and guardrail policies (per workspace and
workspace-wide) and their assignments, observability destinations, private
endpoints, SCIM group mappings and organization settings. It also has kinds
for capacity policies, private providers, external users and files, which the
provider does not manage. OpenRouter publishes no Kubernetes operator.

By the numbers: `openrouterteam/openrouter` 0.3.375 (MIT) has 23 resources
and 208,584 downloads. Operators cover 0. Of this repository's
**29 kinds**, 23 stand in for all 23 of them; the other 6 are for API
resources it has no type for. `docs/coverage` counts the whole API: 22 of its
23 resources have a kind, and `priority.csv` there says why the last, a batch,
has none. A test keeps that list whole.

**Readiness:** every kind is `fake`: proven against the fake API built from
`types.yaml` (`TestEveryKindOnFake`, and the rehearsal cassettes in
`hack/fake/cassettes`), not yet against the real API. The live tests wait on
a test organization's Management API key (`hack/live/live.yaml`).

## How it works

[krm-rest-runtime](https://github.com/highfivelabs/krm-rest-runtime)'s
generator reads OpenRouter's OpenAPI spec and the Terraform provider's
resource list and writes:

- `types.yaml`: per kind, its API calls, path parameters and Terraform equivalents
- `config/crds/`: one CRD per kind, its spec the API's request body
- `zz_generated.report.md`: the full list, and the drafts with what keeps each from being a kind

The spec is pinned in `hack/gen/vendor.yaml` to the copy OpenRouter commits
to its TypeScript SDK
([OpenRouterTeam/typescript-sdk](https://github.com/OpenRouterTeam/typescript-sdk),
`.speakeasy/in.openapi.yaml` at commit `edf40f0d`, 2026-12-28);
`hack/gen/fetch-specs.sh` downloads it. The Terraform provider's v0.3.375
release, which the coverage above counts, was built from an earlier commit of
it (`0df29f48`, 2026-12-04).

Six kinds are hand-written (`hack/gen/kinds/`), for resources whose calls no
OpenAPI item pairs:

- `GuardrailKeyAssignment`, `GuardrailMemberAssignment` and `WorkspaceMember`
  are made and removed by the API's bulk calls, one key or user each, and
  found in their parent's list;
- `GuardrailPolicyAccountBudget`, `...ModelAvailability` and
  `...Moderation` are the three branches of one endpoint
  (`/guardrails/policies/account`, whose body is a oneOf on `policy_type`),
  found in its list. `hack/gen/openrouter/derive.py` writes them from the
  pinned spec.

So is `ExternalUser`: OpenRouter only deactivates one, and refuses to register
it a second time.

One generic manager (`cmd/manager`) runs every kind on krm-rest-runtime's
reconciler: it creates the resource, reads it back every 10 minutes and puts
back anything changed outside Kubernetes, and deletes it with the object.
Spec fields keep the API's own names, so OpenRouter's API reference applies
field for field. Path parameters are spec fields too.

Field descriptions come from the OpenAPI spec, which OpenRouter publishes
under the MIT licence (its `info.license`); `NOTICE` gives the attribution.
Nothing is copied from the Terraform provider's documentation.

## Install

```sh
kubectl kustomize config/default | KO_DOCKER_REPO=<registry> ko resolve -f - | kubectl apply --server-side -f -
```

Then, in each namespace that manages OpenRouter, a Secret with
`managementKey` (a [Management API key](https://openrouter.ai/docs/guides/overview/auth/management-api-keys),
sent as a bearer token) and a Connection named `default`
(`config/samples/connection.yaml`); objects use it unless
`spec.connectionRef.name` names another. An organization-scoped key reaches
every workspace; a workspace-scoped key only its own. Secret values (a BYOK
credential's `key`) go in a Kubernetes Secret, not the spec:
`spec.secretRefs: {<field>: {name, key}}` fills that body field.

OpenRouter describes files as stored with an ordinary API key, not a
management one. Give `File` objects a Connection of their own whose Secret
holds `apiKey` instead of `managementKey`, and name it in
`spec.connectionRef`.

To run only some API groups, install those groups' CRDs from `config/crds`
and pass `--groups` to the manager.

A workspace with a monthly budget and a member:

```yaml
apiVersion: workspace.openrouter.hfl.dev/v1alpha1
kind: Workspace
metadata:
  name: production
spec:
  name: Production
  slug: production
---
apiVersion: workspace.openrouter.hfl.dev/v1alpha1
kind: WorkspaceBudget
metadata:
  name: production-monthly
spec:
  workspaceRef: production
  interval: monthly
  limit_usd: 500
---
apiVersion: workspace.openrouter.hfl.dev/v1alpha1
kind: WorkspaceMember
metadata:
  name: production-alice
spec:
  workspace_id: production
  user_id: user_2dHFtVWx2n56w6HkM0000000000
```

## Kinds

| Kind | Terraform equivalent | Shape | Read |
| --- | --- | --- | --- |
| `api.openrouter.hfl.dev/v1alpha1` `ApiKey` | `openrouter_api_key` | crud | `GET /keys/{hash}` |
| `byok.openrouter.hfl.dev/v1alpha1` `ByokKey` | `openrouter_byok_key` | crud | `GET /byok/{id}` |
| `guardrail.openrouter.hfl.dev/v1alpha1` `Guardrail` | `openrouter_guardrail` | crud | `GET /guardrails/{id}` |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailKeyAssignment` | `openrouter_guardrail_key_assignment` | crud | `GET /guardrails/{guardrail_id}/assignments/keys` (found by `key_hash`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailMemberAssignment` | `openrouter_guardrail_member_assignment` | crud | `GET /guardrails/{guardrail_id}/assignments/members` (found by `user_id`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyAccountBudget` | `openrouter_guardrail_policy_account_budget` | crud | `GET /guardrails/policies/account` (found by `id`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyAccountModelAvailability` | `openrouter_guardrail_policy_account_model_availability` | crud | `GET /guardrails/policies/account` (found by `id`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyAccountModeration` | `openrouter_guardrail_policy_account_moderation` | crud | `GET /guardrails/policies/account` (found by `id`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyBudget` | `openrouter_guardrail_policy_budget` | crud | `GET /guardrails/policies/budget/{id}` |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyModelAvailability` | `openrouter_guardrail_policy_model_availability` | crud | `GET /guardrails/policies/model-availability/{id}` |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyModeration` | `openrouter_guardrail_policy_moderation` | crud | `GET /guardrails/policies/moderation/{id}` |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyScimGroupAssignment` | `openrouter_guardrail_policy_scim_group_assignment` | settings | `GET /guardrails/policies/assignments/scim-groups/{mapping_id}` |
| `observability.openrouter.hfl.dev/v1alpha1` `ObservabilityDestination` | `openrouter_observability_destination` | crud | `GET /observability/destinations/{id}` |
| `organization.openrouter.hfl.dev/v1alpha1` `OrganizationSettings` | `openrouter_organization_settings` | settings | `GET /organization/settings` |
| `private.openrouter.hfl.dev/v1alpha1` `PrivateEndpoint` | `openrouter_private_endpoint` | crud | `GET /private-endpoints/{id}` |
| `scim.openrouter.hfl.dev/v1alpha1` `ScimGroupMapping` | `openrouter_scim_group_mapping` | crud | `GET /scim/group-mappings/{id}` |
| `scim.openrouter.hfl.dev/v1alpha1` `ScimOrganizationRoleMapping` | `openrouter_scim_organization_role_mapping` | crud | `GET /scim/organization-role-mappings` (found by `id`) |
| `workspace.openrouter.hfl.dev/v1alpha1` `Workspace` | `openrouter_workspace` | crud | `GET /workspaces/{id}` |
| `workspace.openrouter.hfl.dev/v1alpha1` `WorkspaceBudget` | `openrouter_workspace_budget` | upsert | `GET /workspaces/{workspace_ref}/budgets/{interval}` |
| `workspace.openrouter.hfl.dev/v1alpha1` `WorkspaceMember` | `openrouter_workspace_member` | crud | `GET /workspaces/{workspace_id}/members` (found by `user_id`) |
| `guardrail.openrouter.hfl.dev/v1alpha1` `GuardrailPolicyCapacity` | none | crud | `GET /guardrails/policies/capacity/{id}` |
| `private.openrouter.hfl.dev/v1alpha1` `PrivateProvider` | none | crud | `GET /private-providers/{slug}` |
| `external.openrouter.hfl.dev/v1alpha1` `ExternalUser` | none | upsert | `GET /external-users/{user}` |
| `file.openrouter.hfl.dev/v1alpha1` `File` | none | crud | `GET /files/{file_id}` |
| `api.openrouter.hfl.dev/v1alpha1` `ApiKeyTag` | none | crud | `GET /api-key-tags/{key}` |
| `shadow.openrouter.hfl.dev/v1alpha1` `ShadowRule` | none | crud | `GET /routing/shadow-rules/{id}` |

**Notes.**

- `GuardrailPolicyCapacity` is an Enterprise beta at OpenRouter, and
  `ShadowRule` an Enterprise private beta: other accounts are refused.
- Deleting an `ApiKeyTag` also removes the tag from every API key that
  carries it, and from the required tag keys of the organization and of
  every workspace.
- Deleting an `ExternalUser` marks the registration inactive; OpenRouter keeps
  the ID. Neither that nor `is_active` stops the user's requests.
- A `File` holds its content in the object, so it is at most about 1 MiB.
  Its content is fixed, and `workspace_id` is required, so that the file is
  always looked for where it was stored.
  The manager keeps every object in memory, so with many large files raise its
  memory limit (256Mi in `config/manager/manager.yaml`) above their total size.
- `ApiKey` manages a key's name, limits and workspace, but does not yet
  hand over the key itself: `POST /keys` answers the secret (`key`) beside
  the `data` envelope, where the runtime does not look for secret outputs.
  Its `disabled` flag, which only the update takes, is not a spec field.
- The per-workspace guardrail policies (`GuardrailPolicyBudget`,
  `...ModelAvailability`, `...Moderation`) require `workspace_id`: the read
  and the delete send it, as an organization-scoped key must.
- Deleting a `ScimGroupMapping` sends `keep_members=true`, the provider's
  default: the workspace members the mapping granted stay, as manually
  managed members.
- Deleting a `GuardrailPolicyScimGroupAssignment` clears its budget, model
  availability and moderation policies; its `rate_limit` (an Enterprise
  beta) is left as it is.
- `ScimOrganizationRoleMapping` has no update: a changed spec is reported as
  drift, to fix by re-creating the object.
- The member and assignment kinds read one page of at most 100 entries: the
  API pages by offset, which the runtime's list reads do not follow yet.

## Not covered

<!-- BEGIN generated: not covered (krmgen.py, from vendor.yaml hardBlocks and draftNotes) -->
Every one of the 23 Terraform gap types has a kind.
<!-- END generated: not covered -->

## For agents (MCP)

`cmd/mcp` serves this repository's kinds over the Model Context Protocol
(stdio), from `types.yaml`, `config/crds` and the live tests' records.
`.mcp.json` registers it, so an agent session opened in this repository has
it without setup. Elsewhere, run it from the repository root:

```sh
go run ./cmd/mcp
```

Its tools: `list_kinds`, `find_kinds_for_terraform`, `describe_kind` (every
field, the REST calls, the live record), `example` (the live-tested spec
where there is one), `validate_manifest` (the CRD schema, as the API server
checks it) and `plan_on_fake` (the controller run against the fake API, with
every REST call it makes). Nothing it does reaches the real API.
krm-rest-runtime's README ("For agents") has the details.

## Regenerate

```sh
hack/gen/generate.sh             # needs python3 + pyyaml, and krm-rest-runtime beside this repo
go test ./...
```

To move to a new provider release: change the spec's commit in
`hack/gen/vendor.yaml` and `hack/gen/fetch-specs.sh` and the version in
`hack/gen/terraform-gaps.json`, delete `hack/gen/specs/`, run
`python3 ../krm-rest-runtime/gen/tfschema.py hack/gen/vendor.yaml`, then
`hack/gen/generate.sh`, and commit what changes. `hack/ci.sh` runs every
check CI runs.

## Licence

Apache-2.0 (`LICENSE`). Field descriptions and samples come from
OpenRouter's OpenAPI spec, MIT-licensed; see `NOTICE`.
