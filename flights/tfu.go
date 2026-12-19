package flights

import (
	"encoding/base64"

	"github.com/rodatboat/go-flights/internal"
	"google.golang.org/protobuf/proto"
)

// searchModeValues holds the companion state_field_5 value that Google Flights
// pairs with each mode in captured URLs. Probes showed the Best/Cheapest tab
// follows the search mode, so these pairs are the ones that were verified.
var searchModeValues = map[SearchMode]struct {
	mode  internal.SearchMode
	value uint32
}{
	Best:     {internal.SearchMode_SEARCH_MODE_BEST, 19},
	Cheapest: {internal.SearchMode_SEARCH_MODE_CHEAPEST, 8},
}

// buildTfuBase64 encodes the sort and search mode as the `tfu` query value.
// It returns false when neither is set, so the parameter can be omitted.
func buildTfuBase64(sort Sort, mode SearchMode) (string, bool) {
	if sort == 0 && mode == 0 {
		return "", false
	}

	state := &internal.TfuState{
		Sort: internal.SortMode(sort),
	}
	if mode != 0 {
		modeValues := searchModeValues[mode]
		state.SearchMode = modeValues.mode
		state.SearchModeValue = proto.Uint32(modeValues.value)
	}

	data, err := proto.Marshal(&internal.Tfu{State: state})
	if err != nil {
		panic("Failed to serialize tfu")
	}
	return base64.RawURLEncoding.EncodeToString(data), true
}
