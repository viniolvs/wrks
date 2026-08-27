package azuredevops

type listResponse[T any] struct {
	Value []T `json:"value"`
}

type identityDTO struct {
	ID          string `json:"id"`
	DisplayName string `json:"displayName"`
	UniqueName  string `json:"uniqueName"`
}

type repositoryDTO struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}
