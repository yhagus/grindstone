import type { AnyExtension, Extensions } from "@tiptap/core";
import type { Node } from "@tiptap/pm/model";
import { VueNodeViewRenderer } from "@tiptap/vue-3";
import type { Component } from "vue";

import PageAttachmentView from "../components/PageAttachmentView.vue";
import PageCalloutView from "../components/PageCalloutView.vue";
import PageDiagramView from "../components/PageDiagramView.vue";
import PageReferenceView from "../components/PageReferenceView.vue";
import { listPageExtensions } from "./pageExtensions";
import type { AttachmentNodeName, PageNodeTexts, ReferenceNodeName } from "./pageNodes";

const VIEWS: Record<AttachmentNodeName | ReferenceNodeName | "callout" | "diagram", Component> = {
  callout: PageCalloutView,
  diagram: PageDiagramView,
  image: PageAttachmentView,
  video: PageAttachmentView,
  file: PageAttachmentView,
  mention: PageReferenceView,
  pageReference: PageReferenceView,
  workItemReference: PageReferenceView,
};

function hasView(name: string): name is keyof typeof VIEWS {
  return name in VIEWS;
}

/**
 * The extensions of a page with what draws their nodes. `describeNode` says what a reference is called now, for
 * a text that the user copies.
 */
export function listDrawnPageExtensions(
  texts: PageNodeTexts,
  describeNode: (node: Node) => string,
): Extensions {
  return listPageExtensions(texts).map((extension: AnyExtension) => {
    if (extension.type !== "node" || !hasView(extension.name)) return extension;
    const view = VIEWS[extension.name];
    const isReference = extension.name === "mention" || extension.name.endsWith("Reference");
    return extension.extend({
      addNodeView: () => VueNodeViewRenderer(view),
      ...(isReference ? { renderText: ({ node }: { node: Node }) => describeNode(node) } : {}),
    });
  });
}
