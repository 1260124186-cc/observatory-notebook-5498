package catalog

import "sort"

type Catalog struct {
	Items  map[string]Label
	Groups map[string]Group
}

func NewCatalog() *Catalog              { return &Catalog{Items: map[string]Label{}, Groups: map[string]Group{}} }
func (c *Catalog) AddLabel(item Label)  { c.Items[item.Name] = item }
func (c *Catalog) AddGroup(group Group) { c.Groups[group.Key] = group }
func (c *Catalog) Label(name string) (Label, bool) {
	item, ok := c.Items[NormalizeName(name)]
	return item, ok
}
func (c *Catalog) Group(key string) (Group, bool) { item, ok := c.Groups[key]; return item, ok }
func (c *Catalog) LabelNames() []string {
	out := []string{}
	for key := range c.Items {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
func (c *Catalog) GroupKeys() []string {
	out := []string{}
	for key := range c.Groups {
		out = append(out, key)
	}
	sort.Strings(out)
	return out
}
func (c *Catalog) Size() int { return len(c.Items) + len(c.Groups) }
func (c *Catalog) Clear()    { c.Items = map[string]Label{}; c.Groups = map[string]Group{} }
