/** A diagram as a picture. In an `<img>`, nothing in it can run, load anything or change the page. */
export interface DrawnDiagram {
  address: string;
  width: number;
  height: number;
}

type Mermaid = Awaited<typeof import("mermaid")>["default"];
let loading: Promise<Mermaid> | undefined;

/** Mermaid is large, so it comes with the first diagram, and each kind of diagram with its first one. */
async function loadMermaid(): Promise<Mermaid> {
  const { default: mermaid } = await import("mermaid");
  mermaid.initialize({
    startOnLoad: false,
    securityLevel: "strict",
    // A diagram that chooses colors of its own could not be read in the other theme.
    secure: ["theme", "themeVariables", "themeCSS"],
  });
  return mermaid;
}

/** Draws the Mermaid `source`. Throws an error whose message says what is wrong with it. */
export async function drawDiagram(source: string, isDark: boolean): Promise<DrawnDiagram> {
  loading ??= loadMermaid();
  let mermaid: Mermaid;
  try {
    mermaid = await loading;
  } catch (error) {
    // The next attempt loads it again.
    loading = undefined;
    throw error;
  }
  const { svg, width, height } = await mermaid.render("diagram", source, {
    config: { theme: isDark ? "dark" : "default" },
  });
  return { address: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(svg)}`, width, height };
}
