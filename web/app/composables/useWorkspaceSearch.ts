import {
  Box,
  CircleCheck,
  FileText,
  Folder,
  FolderKanban,
  List,
  MessageSquare,
  RefreshCw,
  Table,
  User,
} from "@lucide/vue";

import type { components } from "~/generated/api";
import { workspaceSearchMessages } from "~/messages/workspaceSearch";

type Result = components["schemas"]["v1SearchResult"];
type Answer = components["schemas"]["v1SearchWorkspaceResponse"];

const ICONS = {
  project: FolderKanban,
  folder: Folder,
  list: List,
  work_item: CircleCheck,
  page: FileText,
  comment: MessageSquare,
  member: User,
  cycle: RefreshCw,
  module: Box,
  view: Table,
};
const TYPING_PAUSE = 180;
const RECENT_LIMIT = 10;

function viewPath(slug: string, hit: Result): string {
  if (hit.listId) return toNodePath(slug, "list", hit.listId);
  if (hit.folderId) return toNodePath(slug, "folder", hit.folderId);
  if (hit.projectId) return toProjectPath(slug, { id: hit.projectId });
  return `/${slug}/${hit.inMyWork ? "my-work" : "work-items"}`;
}

function destination(slug: string, hit: Result) {
  const { id, kind, key, projectId } = hit;
  switch (kind) {
    case "project":
      return toProjectPath(slug, { id, identifier: key });
    case "page":
    case "folder":
    case "list":
      return toNodePath(slug, kind, id);
    case "work_item":
      return toWorkItemPath(slug, key);
    case "comment":
      return {
        path: hit.pageId ? toNodePath(slug, "page", hit.pageId) : toWorkItemPath(slug, key),
        query: { comment: id },
      };
    case "member":
      return { path: `/${slug}/members`, query: { member: id, position: hit.memberPosition } };
    case "cycle":
      return toCyclePath(slug, { id: projectId }, id);
    case "module":
      return toModulePath(slug, { id: projectId }, id);
    case "view":
      return { path: viewPath(slug, hit), query: { tab: id } };
  }
}

/** The palette keeps only IDs of chosen results, scoped to this session and workspace. */
export function useWorkspaceSearch(text: Ref<string>, open: Ref<boolean>) {
  const { $api, $session } = useNuxtApp();
  const workspace = useOpenWorkspace();
  const messages = useMessages(workspaceSearchMessages);
  const workspaceId = computed(() =>
    $session.activeIdentity.value === "staff" ? workspace.value?.id : undefined,
  );
  const recent = new Map<string, string[]>();
  const query = computed(() => text.value.trim());
  const answer = shallowRef<Answer>();
  const pending = ref(false);
  const failed = ref(false);
  const revision = ref(0);

  function search(id: string, phrase: string, recentIds: string[], signal?: AbortSignal) {
    return unwrap(
      $api.POST("/api/v1/workspaces/{workspaceId}/search", {
        params: { path: { workspaceId: id } },
        body: { query: phrase, recentIds },
        signal,
      }),
    );
  }

  function refresh() {
    revision.value++;
  }

  watch([$session.id, $session.activeIdentity], () => recent.clear(), { flush: "sync" });
  useLiveUpdates(
    () => (open.value ? workspaceId.value : undefined),
    (message) => {
      if (message.type === "refused") {
        if (workspaceId.value) recent.delete(workspaceId.value);
      }
      if (
        [
          "views",
          "refresh",
          "refused",
          "pages",
          "work_items",
          "comments",
          "page_comments",
          "subscribed",
        ].includes(message.type)
      )
        refresh();
    },
  );
  onScopeDispose(onTabReturn(refresh));

  watch(
    [workspaceId, query, open, revision, $session.id],
    ([id, phrase, shown], _, onCleanup) => {
      // A late answer may belong to a previous workspace or to a former reader.
      answer.value = undefined;
      failed.value = false;
      pending.value = false;
      if (!shown || !id) return;
      const ids = phrase ? [] : (recent.get(id) ?? []);
      if (!phrase && !ids.length) return;
      pending.value = true;
      const controller = new AbortController();
      const { signal } = controller;
      const timer = setTimeout(
        async () => {
          try {
            const found = await search(id, phrase, ids, signal);
            if (signal.aborted) return;
            answer.value = found;
            if (!phrase)
              recent.set(
                id,
                found.results.map((hit) => hit.id),
              );
          } catch {
            if (!signal.aborted) failed.value = true;
          } finally {
            if (!signal.aborted) pending.value = false;
          }
        },
        phrase ? TYPING_PAUSE : 0,
      );
      onCleanup(() => {
        clearTimeout(timer);
        controller.abort();
      });
    },
    { flush: "sync" },
  );

  function command(id: string, hit: Result): Command {
    return {
      id: `search:${hit.id}`,
      scope: "workspace",
      icon: ICONS[hit.kind],
      label: hit.key ? nameWorkItem(hit) : hit.title,
      snippet: hit.snippet,
      hint: messages.value.kinds[hit.kind],
      async recheck() {
        try {
          const { results } = await search(id, "", [hit.id]);
          const current = results.find((result) => result.kind === hit.kind);
          if (current) return command(id, current);
        } catch {
          // Without confirmation, the former title and snippet disappear too.
        }
        refresh();
        return undefined;
      },
      run() {
        if (workspace.value?.id !== id) return;
        const others = (recent.get(id) ?? []).filter((known) => known !== hit.id);
        recent.set(id, [hit.id, ...others].slice(0, RECENT_LIMIT));
        return navigateTo(destination(workspace.value.slug, hit));
      },
    };
  }

  const group = computed<CommandGroup | undefined>(() => {
    const id = workspaceId.value;
    if (!id || !answer.value?.results.length) return undefined;
    const { total, results } = answer.value;
    const title =
      total > results.length
        ? messages.value.showing(results.length, total)
        : messages.value.found(total);
    return {
      id: "search",
      title: query.value ? title : messages.value.recent,
      commands: results.map((item) => command(id, item)),
    };
  });

  return { group, workspaceId, pending, failed };
}
