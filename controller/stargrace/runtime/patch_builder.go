package runtime

import (
	"reflect"
	"sort"

	"github.com/yuki/stargrace-framework/controller/stargrace/schema"
)

func BuildPatchDocument(previous, next schema.Document) schema.PatchDocument {
	previousNodes := make(map[string]*schema.Node)
	nextNodes := make(map[string]*schema.Node)

	collectNodesByID(previous.Root, previousNodes)
	collectNodesByID(next.Root, nextNodes)

	idSet := make(map[string]struct{}, len(previousNodes)+len(nextNodes))
	for id := range previousNodes {
		idSet[id] = struct{}{}
	}
	for id := range nextNodes {
		idSet[id] = struct{}{}
	}

	ids := make([]string, 0, len(idSet))
	for id := range idSet {
		ids = append(ids, id)
	}
	sort.Strings(ids)

	updates := make([]schema.NodePatch, 0, len(ids))
	for _, id := range ids {
		beforeNode, hasBefore := previousNodes[id]
		afterNode, hasAfter := nextNodes[id]

		switch {
		case !hasAfter:
			updates = append(updates, schema.NodePatch{ID: id, Node: nil})
		case !hasBefore:
			updates = append(updates, schema.NodePatch{ID: id, Node: cloneNode(afterNode)})
		case !reflect.DeepEqual(beforeNode, afterNode):
			updates = append(updates, schema.NodePatch{ID: id, Node: cloneNode(afterNode)})
		}
	}

	return schema.PatchDocument{
		Type:    schema.MessageTypePatch,
		Updates: updates,
	}
}

func collectNodesByID(node *schema.Node, index map[string]*schema.Node) {
	if node == nil {
		return
	}

	if node.ID != "" {
		index[node.ID] = node
	}

	for _, child := range node.Children {
		collectNodesByID(child, index)
	}
}
