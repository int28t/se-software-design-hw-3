package gateway

import (
	"encoding/json/v2"
	"fmt"
	"net/http"

	"se-software-design-hw-3/internal/api"
	"se-software-design-hw-3/internal/remote"
)

func (s service) readArtifact(response *http.Response, size int64) (api.Artifact, *remote.Failure) {
	defer response.Body.Close()
	var artifact api.Artifact
	if err := json.UnmarshalRead(response.Body, &artifact); err != nil {
		return artifact, s.store.InvalidResponse(err)
	}
	if !api.ValidID(artifact.ID) || artifact.Size != size {
		return artifact, s.store.InvalidResponse(fmt.Errorf("invalid artifact ID or size %d", artifact.Size))
	}
	return artifact, nil
}
