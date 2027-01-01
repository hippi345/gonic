package ctrlsubsonic

import (
	_ "embed"
	"encoding/json"
	"net/http"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"

	"go.senan.xyz/gonic/lastfm"
	"go.senan.xyz/gonic/lastfm/mockclient"
)

//go:embed testdata/artist_get_similar_artist_b.xml
var artistGetSimilarArtistB []byte

// regression for sentriz/gonic#822: folder-mode artist directories use album IDs,
// but getSimilarSongs treated them as leaf albums with no tracks.
func TestGetSimilarSongsArtistFolderID(t *testing.T) {
	t.Parallel()
	f := newFixture(t)

	lastFM := lastfm.NewClientCustom(
		"test-agent",
		mockclient.New(t, func(w http.ResponseWriter, r *http.Request) {
			require.Equal(t, "artist.getSimilar", r.URL.Query().Get("method"))
			require.Equal(t, "artist-a", r.URL.Query().Get("artist"))
			w.WriteHeader(http.StatusOK)
			w.Write(artistGetSimilarArtistB)
		}),
		func() (string, string, string, error) { return "apiKey1", "", "", nil },
	)
	f.contr.lastFMClient = lastFM

	folderID := f.folderID("m-0", "artist-a")
	body := f.query(t, f.contr.ServeGetSimilarSongs, f.admin, url.Values{"id": {folderID}, "count": {"5"}})

	var resp struct {
		Subsonic struct {
			SimilarSongs struct {
				Song []struct {
					ID string `json:"id"`
				} `json:"song"`
			} `json:"similarSongs"`
		} `json:"subsonic-response"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &resp))
	require.NotEmpty(t, resp.Subsonic.SimilarSongs.Song, "folder artist id should resolve to similar tracks")
}
