package models

// AddPDFInput defines the input for the addPDF tool.
type AddPDFInput struct {
	PDF string `json:"pdf" jsonschema:"the base64 encoded PDF content"`
}

// AddPDFOutput defines the output for the addPDF tool.
type AddPDFOutput struct {
	Hash string `json:"hash" jsonschema:"the hash of the PDF"`
}

// SearchDocsInput defines the input for the searchDocs tool.
type SearchDocsInput struct {
	Text       string `json:"text" jsonschema:"the search text"`
	MaxMatches int    `json:"maxMatches" jsonschema:"the maximum number of matches to return"`
}

// SearchDocsOutput defines the output for the searchDocs tool.
type SearchDocsOutput struct {
	Results []SearchResult `json:"results" jsonschema:"the search results"`
}

// SearchResult defines a single search result.
type SearchResult struct {
	Hash       string  `json:"hash" jsonschema:"the hash of the PDF"`
	ChunkIndex int     `json:"chunkIndex" jsonschema:"the index of the chunk"`
	Similarity float64 `json:"similarity" jsonschema:"the similarity score"`
	Text       string  `json:"text" jsonschema:"the text of the chunk"`
}

// GetPDFInput defines the input for the getPDF tool.
type GetPDFInput struct {
	Hash string `json:"hash" jsonschema:"the hash of the PDF"`
}

// GetPDFOutput defines the output for the getPDF tool.
type GetPDFOutput struct {
	PDF string `json:"pdf" jsonschema:"the base64 encoded PDF content"`
}

// BlacklistUserInput defines the input for the blacklistUser tool.
type BlacklistUserInput struct {
	UserID string `json:"userId" jsonschema:"the ID of the user to blacklist"`
}

// BlacklistUserOutput defines the output for the blacklistUser tool.
type BlacklistUserOutput struct {
	Success bool `json:"success" jsonschema:"whether the user was blacklisted successfully"`
}

// ResetTokenQuotaInput defines the input for the resetTokenQuota tool.
type ResetTokenQuotaInput struct {
	UserID string `json:"userId" jsonschema:"the ID of the user to reset the token quota for"`
}

// ResetTokenQuotaOutput defines the output for the resetTokenQuota tool.
type ResetTokenQuotaOutput struct {
	Success bool `json:"success" jsonschema:"whether the token quota was reset successfully"`
}

// ShowUsageInput defines the input for the showUsage tool.
type ShowUsageInput struct {
	UserID string `json:"userId" jsonschema:"the ID of the user to show the usage for"`
}

// ShowUsageOutput defines the output for the showUsage tool.
type ShowUsageOutput struct {
	Usage int64 `json:"usage" jsonschema:"the token usage of the user"`
}

// ListUsersInput defines the input for the listUsers tool.
type ListUsersInput struct {
}

// ListUsersOutput defines the output for the listUsers tool.
type ListUsersOutput struct {
	Users []User `json:"users" jsonschema:"the list of users"`
}

// User defines a single user.
type User struct {
	ID         string `json:"id" jsonschema:"the ID of the user"`
	TokenQuota int64  `json:"tokenQuota" jsonschema:"the token quota of the user"`
	Usage      int64  `json:"usage" jsonschema:"the token usage of the user"`
}