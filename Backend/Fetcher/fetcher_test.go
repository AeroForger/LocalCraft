package fetcher

import (
	"reflect"
	"testing"
)

func TestLatestReleaseIDsSkipsSnapshotsAndLimitsResults(t *testing.T) {
	versions := []Version{
		{ID: "1.21.6", Type: "release"},
		{ID: "25w01a", Type: "snapshot"},
		{ID: "1.21.5", Type: "release"},
		{ID: "1.21.4", Type: "release"},
		{ID: "25w02a", Type: "snapshot"},
		{ID: "1.21.3", Type: "release"},
		{ID: "1.21.2", Type: "release"},
		{ID: "1.21.1", Type: "release"},
	}

	got := latestReleaseIDs(versions, 5)
	want := []string{"1.21.6", "1.21.5", "1.21.4", "1.21.3", "1.21.2"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("latestReleaseIDs() = %v, want %v", got, want)
	}
}

func TestLatestReleaseIDsHandlesShorterManifest(t *testing.T) {
	versions := []Version{
		{ID: "25w01a", Type: "snapshot"},
		{ID: "1.21.6", Type: "release"},
	}

	got := latestReleaseIDs(versions, 5)
	want := []string{"1.21.6"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("latestReleaseIDs() = %v, want %v", got, want)
	}
}
