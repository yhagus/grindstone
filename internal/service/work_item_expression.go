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
