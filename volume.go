package mangodex

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

const (
	MangaAggregatePath = "/manga/%s/aggregate"
)

// VolumeResponse: Volume response type, this differs from the common DexResponse type.
type VolumeResponse struct {
	Result  string     `json:"result"`
	Volumes VolumeList `json:"volumes"`
}

type VolumeList map[string]*Volume

func (v *VolumeList) UnmarshalJSON(data []byte) error {
	var volumes map[string]*Volume
	if err := json.Unmarshal(data, &volumes); err == nil {
		*v = volumes
		return nil
	}

	// the api sends a json array instead of an object when the keys are sequential ("0", "1", ...)
	var list []*Volume
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("decode volume list: unexpected json %.100s", data)
	}
	*v = make(map[string]*Volume, len(list))
	for _, volume := range list {
		if volume != nil {
			(*v)[volume.Volume] = volume
		}
	}
	return nil
}

// VolumeService : Provides volume services provided by the API (manga/id/aggregate).
type VolumeService service

// Volume: Struct containing information on a volume.
type Volume struct {
	Volume   string            `json:"volume"`
	Count    int               `json:"count"`
	Chapters VolumeChapterList `json:"chapters"`
}

type VolumeChapterList map[string]VolumeChapter

func (v *VolumeChapterList) UnmarshalJSON(data []byte) error {
	var chapters map[string]VolumeChapter
	if err := json.Unmarshal(data, &chapters); err == nil {
		*v = chapters
		return nil
	}

	// same as VolumeList: sequential keys come as an array
	var list []VolumeChapter
	if err := json.Unmarshal(data, &list); err != nil {
		return fmt.Errorf("decode volume chapter list: unexpected json %.100s", data)
	}
	*v = make(map[string]VolumeChapter, len(list))
	for _, chapter := range list {
		(*v)[chapter.Chapter] = chapter
	}
	return nil
}

// VolumeChapter: Chapter data specific to the volumes list. This is different to the actual Chapter data.
type VolumeChapter struct {
	Chapter       string   `json:"chapter"`
	ID            string   `json:"id"`
	Others        []string `json:"others"`
	Count         int      `json:"count"`
	IsUnavailable bool     `json:"isUnavailable"`
}

// List: Get a list of manga volumes.
//
// https://api.mangadex.org/docs/redoc.html#tag/Manga/operation/get-manga-aggregate
func (s *VolumeService) List(id string, params url.Values) (volumeList map[string]*Volume, err error) {
	return s.ListContext(context.Background(), id, params)
}

// ListContext: Same as List, with a context.
func (s *VolumeService) ListContext(ctx context.Context, id string, params url.Values) (volumeList map[string]*Volume, err error) {
	u, _ := url.Parse(s.client.baseAPI)
	u.Path = fmt.Sprintf(MangaAggregatePath, id)
	u.RawQuery = params.Encode()

	var res VolumeResponse
	err = s.client.RequestAndDecode(ctx, http.MethodGet, u.String(), nil, &res)
	if err != nil {
		return nil, fmt.Errorf("list volumes for manga %q: %w", id, err)
	}

	return res.Volumes, nil
}
