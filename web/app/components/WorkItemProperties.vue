<script setup lang="ts">
import type { components } from "~/generated/api";
import { customFieldMessages } from "~/messages/customFields";
import { cycleMessages } from "~/messages/cycles";
import { moduleMessages } from "~/messages/modules";
import { workItemMessages } from "~/messages/workItems";
import { workItemViewMessages } from "~/messages/workItemView";

/**
 * The properties of the open work item, custom fields included, in the order of the user. One that the user
 * may not view does not appear.
 */
const props = defineProps<{
  workspace: components["schemas"]["v1WorkspaceView"];
  openItem: OpenWorkItem;
  item: WorkItem;
}>();

/** The ID is a key by which the API knows the property, so that the account can keep the order. */
interface ShownProperty {
  id: string;
  label: string;
  customField?: WorkItemCustomField;
  /** The value of a property that nobody edits. */
  record?: string;
}

const messages = useMessages(workItemMessages);
const viewTexts = useMessages(workItemViewMessages);
const fieldTexts = useMessages(customFieldMessages);
const cycleTexts = useMessages(cycleMessages);
const moduleTexts = useMessages(moduleMessages);
const { formatDateTime } = useDates();
const { tree } = useWorkspaceTree();
const arrangementId = useId();
const { offered, areChoicesUnavailable, priorities, nameChoice, reload } = useWorkItemChoices(
  props.workspace.id,
  () => props.item,
);
const {
  fields: customFields,
  failure: customFieldsFailure,
  reload: reloadCustomFields,
} = useWorkItemCustomFields(props.workspace.id, () => props.item);

/** The list and what holds it, as far as the user can open that. */
const place = computed(() => {
  const list = tree.value?.find(props.item.listId);
  if (!tree.value || !list) return [];
  return [...tree.value.ancestorsOf(list.id), list].flatMap((entry) =>
    entry.isPathOnly
      ? []
      : [{ id: entry.id, name: entry.name, path: findEntryPath(props.workspace.slug, entry) }],
  );
});

const properties = computed((): ShownProperty[] => {
  const { item } = props;
  const { fields, details } = messages.value;
  const dates = [
    item.startDate !== undefined && fields.startDate,
    item.dueDate !== undefined && fields.dueDate,
  ].filter((label) => label !== false);

  const shown: (ShownProperty | false)[] = [
    { id: "status", label: fields.status },
    item.typeId !== undefined && { id: "type", label: fields.typeId },
    item.priorityId !== undefined && { id: "priority", label: fields.priorityId },
    item.estimateId !== undefined && { id: "estimate", label: fields.estimateId },
    item.assignees !== undefined && { id: "assignees", label: fields.assignees },
    // Both dates are edited together.
    dates.length > 0 && { id: "start_date", label: dates.join(", ") },
    item.labelIds !== undefined && { id: "labels", label: fields.labelIds },
    item.cycles !== undefined && { id: "cycles", label: cycleTexts.value.title },
    item.modules !== undefined && { id: "modules", label: moduleTexts.value.title },
    item.reviewLink !== undefined && { id: "review_link", label: fields.reviewLink },
    ...(customFields.value ?? []).map((customField) => ({
      id: customField.field.key,
      label: customField.field.name,
      customField,
    })),
    place.value.length > 0 && { id: "list", label: details.place },
    {
      id: "created_by",
      label: details.createdBy,
      record: item.createdBy?.name ?? details.deletedUser,
    },
    { id: "created_at", label: details.createdAt, record: formatDateTime(item.createdAt) },
    { id: "updated_at", label: details.updatedAt, record: formatDateTime(item.updatedAt) },
  ];
  return shown.filter((property) => property !== false);
});

/** The work item knows the label itself, for whoever may not read the scale of the project. */
function nameEstimate(id: string): string {
  const { estimateId, estimateLabel } = props.item;
  return (id === estimateId && estimateLabel) || nameChoice(id);
}

const { arranged, isArranged, move, reset } = usePropertyOrder(
  props.workspace.id,
  () => properties.value,
);
const isArranging = ref(false);
</script>

<template>
  <WorkItemSection
    :workspace-id="workspace.id"
    name="properties"
    :title="messages.details.properties"
  >
    <Button
      type="button"
      variant="outline"
      size="sm"
      class="touch-target"
      :aria-expanded="isArranging"
      :aria-controls="arrangementId"
      @click="isArranging = !isArranging"
    >
      {{ isArranging ? viewTexts.arrange.close : viewTexts.arrange.open }}
    </Button>
    <div v-show="isArranging" :id="arrangementId" class="space-y-3 rounded-md border p-3">
      <p class="text-sm text-muted-foreground">{{ viewTexts.arrange.detail }}</p>
      <ArrangeableList :title="viewTexts.arrange.title" :items="arranged" @move="move" />
      <Button
        type="button"
        variant="outline"
        size="sm"
        class="h-auto touch-target min-h-8 whitespace-normal aria-disabled:opacity-50"
        :aria-disabled="!isArranged"
        @click="reset"
      >
        {{ viewTexts.arrange.reset }}
      </Button>
    </div>

    <div v-for="{ id, label, customField, record } in arranged" :key="id" class="space-y-2">
      <!-- Another list can have another workflow, so the choice of a status starts afresh there. -->
      <WorkItemStatusProperty
        v-if="id === 'status'"
        :key="`status:${item.listId}`"
        :workspace-id="workspace.id"
        :open-item="openItem"
        :item="item"
      />
      <WorkItemChoiceProperty
        v-else-if="id === 'type'"
        field="typeId"
        :open-item="openItem"
        :offered="offered?.types ?? []"
        :name-choice="nameChoice"
        @outdated="reload"
      />
      <WorkItemChoiceProperty
        v-else-if="id === 'priority'"
        field="priorityId"
        :open-item="openItem"
        :offered="priorities"
        :name-choice="nameChoice"
        @outdated="reload"
      />
      <WorkItemChoiceProperty
        v-else-if="id === 'estimate'"
        field="estimateId"
        :open-item="openItem"
        :offered="listEstimates(offered?.estimationScale)"
        :name-choice="nameEstimate"
        :hint="areChoicesUnavailable ? messages.estimatesUnavailable : undefined"
        @outdated="reload"
      />
      <WorkItemPeopleProperty
        v-else-if="id === 'assignees'"
        :workspace-id="workspace.id"
        :open-item="openItem"
        :item="item"
      />
      <WorkItemDatesProperty v-else-if="id === 'start_date'" :open-item="openItem" />
      <WorkItemLabelsProperty
        v-else-if="id === 'labels'"
        :open-item="openItem"
        :labels="offered?.labels"
        :name-choice="nameChoice"
        @outdated="reload"
      />
      <WorkItemCyclesProperty
        v-else-if="id === 'cycles'"
        :key="`cycles:${item.id}:${item.projectId}`"
        :workspace-id="workspace.id"
        :workspace-slug="workspace.slug"
        :open-item="openItem"
        :item="item"
      />
      <WorkItemModulesProperty
        v-else-if="id === 'modules'"
        :key="`modules:${item.id}:${item.projectId}`"
        :workspace-id="workspace.id"
        :workspace-slug="workspace.slug"
        :open-item="openItem"
        :item="item"
      />
      <WorkItemTextProperty
        v-else-if="id === 'review_link'"
        field="reviewLink"
        :open-item="openItem"
      />
      <WorkItemCustomFieldProperty
        v-else-if="customField"
        :key="customField.field.id"
        :workspace="workspace"
        :open-item="openItem"
        :list-id="item.listId"
        :custom-field="customField"
        @outdated="reloadCustomFields"
      />
      <div v-else class="space-y-1 text-sm">
        <p class="font-medium">{{ label }}</p>
        <ul v-if="id === 'list'" class="flex flex-wrap gap-x-3">
          <li v-for="entry in place" :key="entry.id">
            <NuxtLink
              :to="entry.path"
              class="inline-flex touch-target items-center rounded-sm wrap-anywhere underline underline-offset-4"
            >
              {{ entry.name }}
            </NuxtLink>
          </li>
        </ul>
        <p v-else class="wrap-anywhere">{{ record }}</p>
      </div>
    </div>

    <template v-if="item.customFields && !customFields">
      <LoadFailure
        v-if="customFieldsFailure"
        :error="customFieldsFailure"
        @retry="reloadCustomFields"
      />
      <p v-else role="status" class="text-sm text-muted-foreground">
        {{ fieldTexts.value.loading }}
      </p>
    </template>
  </WorkItemSection>
</template>
