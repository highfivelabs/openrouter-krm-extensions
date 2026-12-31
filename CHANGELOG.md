# Changelog

## [Unreleased]

The OpenRouter spec pin moves from `0df29f48` (2026-12-04) to `edf40f0d`
(2026-12-28).

### Removed

- **BREAKING:** `ApiKey` no longer has `spec.external.api_key`, the
  partner-supplied key: OpenRouter's `POST /keys` stopped taking it. Remove
  the field from your manifests before you apply the new CRD, which refuses
  it. `spec.external.user` stays.

### Added

- `ApiKeyTag`: a tag key of the organization, with its lock and approved
  values.
- `ShadowRule`: copies a share of one model's traffic to another target
  (an Enterprise private beta at OpenRouter).
- New fields: `ApiKey` `spec.tags`; `Guardrail` `spec.enforce_verified_zdr`
  and `spec.content_filters[].name`; `spec.enforce_verified_zdr` on the model
  availability policy and `spec.content_filters[].name` on the moderation
  policy; `OrganizationSettings` `spec.api_key_tag_policy`; more `ByokKey`
  providers, SCIM roles and observability filter fields.
