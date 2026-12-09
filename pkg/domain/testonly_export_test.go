package domain

// IsRecognizedResourceActionKey reports whether name is a primary execution key or response block.
func IsRecognizedResourceActionKey(name string) bool {
	return name == resourceActionAPIResponse || IsPrimaryResourceTypeName(name)
}
