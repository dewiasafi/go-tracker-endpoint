package tracer

import "gosearch-gogo/internal/model"

func TraceEndpoint(root, endpoint string) ([]model.ApiDef, []model.Usage) {
	apis := findEndPointDefinitions(root, endpoint)
	usages := findFunctionUsages(root, apis)

	return apis, usages
}
