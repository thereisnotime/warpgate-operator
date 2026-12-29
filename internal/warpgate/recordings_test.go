package warpgate

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRecordings(t *testing.T) {
	for name, tc := range map[string]struct {
		body        string
		wantEnabled *bool
		wantKind    string
	}{
		"disk":        {`{"recordings_enable":true,"recordings_storage":{"kind":"Disk","path":"/data/recordings"}}`, new(true), "Disk"},
		"s3":          {`{"recordings_enable":false,"recordings_storage":{"kind":"S3","bucket":"b","endpoint":null,"scratch_path":null}}`, new(false), "S3"},
		"unsupported": {`{"record_scp":true}`, nil, ""},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			got, err := NewTestClient(srv.URL).GetRecordings()
			if err != nil {
				t.Fatal(err)
			}
			if (got.Enable == nil) != (tc.wantEnabled == nil) || (got.Enable != nil && *got.Enable != *tc.wantEnabled) {
				t.Errorf("unexpected Enable: %v", got.Enable)
			}
			if (got.Storage == nil) != (tc.wantKind == "") || (got.Storage != nil && got.Storage.Kind != tc.wantKind) {
				t.Errorf("unexpected Storage: %+v", got.Storage)
			}
		})
	}
}

// Warpgate applies every field present in the PUT, so the body must carry
// nothing but the recording parameters that were set.
func TestUpdateRecordings_SendsOnlySetFields(t *testing.T) {
	var body map[string]any
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut || r.URL.Path != "/@warpgate/admin/api/parameters" {
			t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
		}
		_ = json.NewDecoder(r.Body).Decode(&body)
		w.WriteHeader(http.StatusCreated)
	}))
	defer srv.Close()

	if err := NewTestClient(srv.URL).UpdateRecordings(RecordingsParameters{Enable: new(false)}); err != nil {
		t.Fatal(err)
	}
	if len(body) != 1 || body["recordings_enable"] != false {
		t.Errorf("unexpected body: %v", body)
	}
}

func TestTestRecordingsStorage(t *testing.T) {
	for name, tc := range map[string]struct {
		status  int
		body    string
		want    string
		wantErr bool
	}{
		"success":        {http.StatusOK, `{"success":true,"error":null}`, "", false},
		"failure":        {http.StatusOK, `{"success":false,"error":"NoSuchBucket"}`, "NoSuchBucket", false},
		"silent failure": {http.StatusOK, `{"success":false}`, "unknown error", false},
		"api error":      {http.StatusForbidden, ``, "", true},
	} {
		t.Run(name, func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.Method != http.MethodPost || r.URL.Path != "/@warpgate/admin/api/parameters/recordings-storage/test" {
					t.Errorf("unexpected %s %s", r.Method, r.URL.Path)
				}
				w.WriteHeader(tc.status)
				_, _ = io.WriteString(w, tc.body)
			}))
			defer srv.Close()

			got, err := NewTestClient(srv.URL).TestRecordingsStorage(RecordingsStorage{Kind: RecordingsStorageKindS3})
			if (err != nil) != tc.wantErr || got != tc.want {
				t.Errorf("got %q, %v", got, err)
			}
		})
	}
}
