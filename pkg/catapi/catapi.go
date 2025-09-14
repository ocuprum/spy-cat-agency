package catapi

import (
	"encoding/json"
	"net/http"
	"sync"
)

var (
	errLoadBreeds error
	breeds        map[string]struct{}
	breedsOnce    sync.Once
)

func Breeds() error {
	breedsOnce.Do(func() {
		resp, err := http.Get("https://api.thecatapi.com/v1/breeds") //nolint:noctx
		if err != nil {
			errLoadBreeds = err
			return
		}

		defer resp.Body.Close()

		var breedObjects []struct {
			Name string `json:"name"`
		}

		if err := json.NewDecoder(resp.Body).Decode(&breedObjects); err != nil {
			errLoadBreeds = err
			return
		}

		breeds = make(map[string]struct{})
		for _, b := range breedObjects {
			breeds[b.Name] = struct{}{}
		}
	})

	return errLoadBreeds
}

func IsValidBreed(breed string) bool {
	_, ok := breeds[breed]
	return ok
}
