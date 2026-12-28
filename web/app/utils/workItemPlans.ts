/** Something with which a project plans and that has the work item, such as a cycle. */
export interface WorkItemPlan {
  id: string;
  name: string;
}

/** A plan to which the user could add the work item. */
export interface OfferedPlan extends WorkItemPlan {
  /** Tells more than the name, such as how far the plan is. */
  label: string;
}

/** What the property of a work item says about one kind of plan. */
export interface PlanPropertyTexts {
  /** The button that opens the form. */
  open: string;
  /** Names one plan, for the field. */
  plan: string;
  choose: string;
  loading: string;
  noOther: string;
  /** The user sent the form without a choice. */
  missing: string;
}
