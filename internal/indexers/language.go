package indexers

// Language is the language a definition-based indexer says it is in
// ("ru-RU"), read from the definitions already on disk (nothing is
// downloaded); empty for an API indexer or one whose definition is not cached.
func (i Instance) Language() string {
	if i.Cardigann == nil || i.Cardigann.Store == nil || i.DefinitionID == "" {
		return ""
	}
	sum, ok := i.Cardigann.Store.CachedSummary(i.DefinitionID)
	if !ok {
		return ""
	}
	return sum.Language
}
