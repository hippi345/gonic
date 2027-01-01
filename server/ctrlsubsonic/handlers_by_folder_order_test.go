package ctrlsubsonic

import (
	"encoding/json"
	"net/url"
	"testing"

	"github.com/stretchr/testify/require"
)

// regression for sentriz/gonic#827: partial rescan leaves tag_disc_number as NULL on
// new rows and 0 on updated rows; SQLite sorts NULL before 0.
func TestMusicDirectoryTrackOrderMixedNullDiscNumber(t *testing.T) {
	t.Parallel()
	f := newFixture(t)

	var tracks []struct {
		ID int
	}
	require.NoError(t, f.dbc.Raw(
		`SELECT id FROM tracks WHERE album_id=? ORDER BY tag_track_number`,
		f.albumAA.ID,
	).Scan(&tracks).Error)
	require.Len(t, tracks, 3)

	// match a partial rescan: some files were updated (disc stored as 0), others untouched (NULL).
	require.NoError(t, f.dbc.Exec(`UPDATE tracks SET tag_disc_number=NULL WHERE id=?`, tracks[0].ID).Error)
	require.NoError(t, f.dbc.Exec(`UPDATE tracks SET tag_disc_number=0 WHERE id=?`, tracks[1].ID).Error)
	require.NoError(t, f.dbc.Exec(`UPDATE tracks SET tag_disc_number=NULL WHERE id=?`, tracks[2].ID).Error)

	body := f.query(t, f.contr.ServeGetMusicDirectory, f.admin, url.Values{"id": {f.albumAA.SID().String()}})

	var resp struct {
		Subsonic struct {
			Directory struct {
				Child []struct {
					Track int `json:"track"`
				} `json:"child"`
			} `json:"directory"`
		} `json:"subsonic-response"`
	}
	require.NoError(t, json.Unmarshal([]byte(body), &resp))

	var got []int
	for _, ch := range resp.Subsonic.Directory.Child {
		got = append(got, ch.Track)
	}
	require.Equal(t, []int{1, 2, 3}, got, "tracks should sort by tag_track_number when disc number is NULL or zero")
}
