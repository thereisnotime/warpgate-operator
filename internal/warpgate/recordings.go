package warpgate

// Discriminator values of Warpgate's recording storage and S3 credential unions.
const (
	RecordingsStorageKindS3 = "S3"
	S3CredentialsModeStatic = "Static"
)

// RecordingsParameters is the session recording part of Warpgate's global
// parameters. It is separate from Parameters because PUT changes every field
// that is present: a nil field here leaves the stored value alone.
type RecordingsParameters struct {
	Enable  *bool              `json:"recordings_enable,omitempty"`
	Storage *RecordingsStorage `json:"recordings_storage,omitempty"`
}

// RecordingsStorage is Warpgate's recordings_storage value. The fields other
// than Kind describe the S3 variant and stay empty when another one is decoded.
type RecordingsStorage struct {
	Kind                 string        `json:"kind"`
	Bucket               string        `json:"bucket"`
	Region               string        `json:"region"`
	Endpoint             string        `json:"endpoint,omitempty"`
	PathStyle            bool          `json:"path_style"`
	Prefix               string        `json:"prefix"`
	Credentials          S3Credentials `json:"credentials"`
	ScratchPath          string        `json:"scratch_path,omitempty"` // Warpgate 0.30+
	ServeThroughWarpgate bool          `json:"serve_through_warpgate"` // Warpgate 0.31+
}

// S3Credentials holds the credentials for S3 storage. Warpgate never returns
// SecretAccessKey.
type S3Credentials struct {
	Mode            string `json:"mode"`
	AccessKeyID     string `json:"access_key_id,omitempty"`
	SecretAccessKey string `json:"secret_access_key,omitempty"`
}

// GetRecordings returns the current recording parameters. Both fields are nil
// on Warpgate versions older than 0.27, which have no such parameters.
func (c *Client) GetRecordings() (*RecordingsParameters, error) {
	var params RecordingsParameters
	if err := c.Get("/parameters", &params); err != nil {
		return nil, err
	}
	return &params, nil
}

// UpdateRecordings changes only the recording parameters set in params.
func (c *Client) UpdateRecordings(params RecordingsParameters) error {
	return c.Put("/parameters", params, nil)
}

// TestRecordingsStorage makes Warpgate write and delete an object in storage.
// It returns the failure Warpgate reports, or "" when the storage works.
func (c *Client) TestRecordingsStorage(storage RecordingsStorage) (string, error) {
	var result struct {
		Success bool   `json:"success"`
		Error   string `json:"error"`
	}
	if err := c.Post("/parameters/recordings-storage/test", storage, &result); err != nil {
		return "", err
	}
	if !result.Success && result.Error == "" {
		return "unknown error", nil
	}
	return result.Error, nil
}
