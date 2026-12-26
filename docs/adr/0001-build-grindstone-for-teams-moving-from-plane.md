# Build Grindstone for teams moving from Plane

Grindstone will be an independently implemented, self-hostable project management product under the repository's [MIT license](../../LICENSE). We will use Go with Kratos and Nuxt with Vue, taking Plane Community Edition as the reference for familiar navigation, layouts, keyboard shortcuts and workflows. This lets teams keep their working habits while Grindstone can evolve its own behavior.

## Consequences

- Version 1 serves internal teams first. Users can plan work, collaborate, review changes and report on delivery within Grindstone. Keep the [developer API and generic webhooks](0013-keep-version-one-independent-of-external-services.md) available for team-owned tools.
- One installation can serve multiple independent [workspaces](../../GLOSSARY.md). Billing and subscriptions are deferred.
- The [Plane feature catalogue](../research/plane-1.5.3.md#feature-catalogue) sets the long-term scope. Build and validate Grindstone with its own data first. Users must be able to set up a workspace and manage projects without connecting to Plane.
- The Plane importer and the migration itself belong to a separate, later specification. That work will use the source PostgreSQL database and object storage. Plane's [work item export](https://github.com/makeplane/plane/blob/v1.5.3/apps/api/plane/utils/exporters/schemas/issue.py#L90-L165) includes attachment references and leaves out page content and full activity history.
- The later import must support dry runs, repeatable execution and validation. Preserve work item keys, relationships, authorship, timestamps, comments, attachments and history, and report any omissions.
