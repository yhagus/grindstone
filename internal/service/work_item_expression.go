package service

import (
	v1 "grindstone/api/workspace/v1"
	"grindstone/internal/biz"
)

// workItemExpression returns the expression in a request, right or wrong.
func workItemExpression(in *v1.WorkItemExpression) biz.WorkItemExpression {
	out := biz.WorkItemExpression{All: expressionNodes(in.All), Any: expressionNodes(in.Any)}
	if c := in.Condition; c != nil {
		out.Condition = &biz.WorkItemCondition{Field: c.Field, Operator: biz.ConditionOperator(c.Operator)}
		for _, o := range c.Operands {
			operand := biz.ConditionOperand{Text: o.Text, Boolean: o.Boolean, Me: o.GetMe()}
			if d := o.RelativeDate; d != nil {
				operand.RelativeDate = &biz.RelativeDate{Unit: biz.DateUnit(d.Unit), Offset: int(d.Offset)}
			}
			out.Condition.Operands = append(out.Condition.Operands, operand)
		}
	}
	return out
}

// expressionNodes returns nil only for a list that the request leaves out.
func expressionNodes(in *v1.WorkItemExpression_Nodes) []biz.WorkItemExpression {
	if in == nil {
		return nil
	}
	nodes := make([]biz.WorkItemExpression, len(in.Values))
	for i, node := range in.Values {
		nodes[i] = workItemExpression(node)
	}
	return nodes
}

// workItemExpressionView returns e as a request would write it.
func workItemExpressionView(e biz.WorkItemExpression) *v1.WorkItemExpression {
	out := &v1.WorkItemExpression{All: expressionNodeViews(e.All), Any: expressionNodeViews(e.Any)}
	if c := e.Condition; c != nil {
		out.Condition = &v1.WorkItemExpression_Condition{Field: c.Field, Operator: string(c.Operator)}
		for _, o := range c.Operands {
			operand := &v1.WorkItemExpression_Operand{Text: o.Text, Boolean: o.Boolean}
			if o.Me {
				operand.Me = new(true)
			}
			if d := o.RelativeDate; d != nil {
				operand.RelativeDate = &v1.WorkItemExpression_RelativeDate{Unit: string(d.Unit), Offset: int32(d.Offset)}
			}
			out.Condition.Operands = append(out.Condition.Operands, operand)
		}
	}
	return out
}

func expressionNodeViews(nodes []biz.WorkItemExpression) *v1.WorkItemExpression_Nodes {
	if nodes == nil {
		return nil
	}
	out := &v1.WorkItemExpression_Nodes{}
	for _, node := range nodes {
		out.Values = append(out.Values, workItemExpressionView(node))
	}
	return out
}

func workItemSorts(in []*v1.QueryWorkItemsRequest_Sort) []biz.WorkItemSort {
	var sorts []biz.WorkItemSort
	for _, sort := range in {
		sorts = append(sorts, biz.WorkItemSort{Field: sort.Field, Descending: sort.Descending})
	}
	return sorts
}
