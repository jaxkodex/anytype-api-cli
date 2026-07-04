package anytype

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/jaxkodex/anytype-api-cli/internal/api"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// objectResponseOK is a minimal but valid ObjectResponse body the stub server
// can return for a successful create.
const objectResponseOK = `{"object":{"id":"obj1","name":"test"}}`

func TestCreateObject(t *testing.T) {
	tests := []struct {
		name    string
		stub    responseStub
		wantErr string
	}{
		{"success 201", responseStub{http.StatusCreated, "application/json", objectResponseOK}, ""},
		{"400 invalid request", responseStub{http.StatusBadRequest, "application/json", `{"message":"bad"}`}, "invalid request: bad"},
		{"401 unauthorized", responseStub{http.StatusUnauthorized, "application/json", `{}`}, "unauthorized"},
		{"429 rate limited", responseStub{http.StatusTooManyRequests, "application/json", `{"message":"slow"}`}, "rate limited: slow"},
		{"500 server error", responseStub{http.StatusInternalServerError, "application/json", `{"message":"boom"}`}, "server error: boom"},
		{"unexpected status", responseStub{http.StatusBadGateway, "text/plain", "x"}, "unexpected response (HTTP 502)"},
	}

	body := api.CreateObjectRequest{TypeKey: "page", Name: ptr("test")}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var captured *capturedReq
			c := newStubClient(t, tc.stub, &captured)

			res, err := c.CreateObject(context.Background(), "sp1", body)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, res)
		})
	}

	t.Run("request is POST to the space objects endpoint", func(t *testing.T) {
		var captured *capturedReq
		c := newStubClient(t, responseStub{http.StatusCreated, "application/json", objectResponseOK}, &captured)

		_, err := c.CreateObject(context.Background(), "sp1", body)
		require.NoError(t, err)
		require.NotNil(t, captured)
		assert.Equal(t, http.MethodPost, captured.Method)
		assert.Equal(t, "/v1/spaces/sp1/objects", captured.Path)
	})

	// Regression for #17: the generated Icon field is a pointer to a nullable
	// schema tagged `json:"icon"` without omitempty, so a nil Icon would
	// otherwise marshal to `"icon": null`, which the API rejects with HTTP 400
	// "invalid icon format". The wrapper must drop the key entirely.
	t.Run("omits icon field when no icon is set", func(t *testing.T) {
		var captured *capturedReq
		c := newStubClient(t, responseStub{http.StatusCreated, "application/json", objectResponseOK}, &captured)

		_, err := c.CreateObject(context.Background(), "sp1", body)
		require.NoError(t, err)
		require.NotNil(t, captured)

		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(captured.Body, &fields))
		_, hasIcon := fields["icon"]
		assert.False(t, hasIcon, "icon key must be omitted, got body: %s", captured.Body)
		assert.Equal(t, `"page"`, string(fields["type_key"]))
	})

	t.Run("sends icon field when an icon is set", func(t *testing.T) {
		var captured *capturedReq
		c := newStubClient(t, responseStub{http.StatusCreated, "application/json", objectResponseOK}, &captured)

		withIcon := api.CreateObjectRequest{TypeKey: "page", Name: ptr("test"), Icon: emojiIcon(t, "📄")}
		_, err := c.CreateObject(context.Background(), "sp1", withIcon)
		require.NoError(t, err)
		require.NotNil(t, captured)

		var got api.CreateObjectRequest
		require.NoError(t, json.Unmarshal(captured.Body, &got))
		require.NotNil(t, got.Icon)
		ei, err := got.Icon.AsEmojiIcon()
		require.NoError(t, err)
		require.NotNil(t, ei.Emoji)
		assert.Equal(t, "📄", *ei.Emoji)
	})
}

func TestUpdateObject(t *testing.T) {
	tests := []struct {
		name    string
		stub    responseStub
		wantErr string
	}{
		{"success 200", responseStub{http.StatusOK, "application/json", objectResponseOK}, ""},
		{"400 invalid request", responseStub{http.StatusBadRequest, "application/json", `{"message":"bad"}`}, "invalid request: bad"},
		{"401 unauthorized", responseStub{http.StatusUnauthorized, "application/json", `{}`}, "unauthorized"},
		{"404 not found", responseStub{http.StatusNotFound, "application/json", `{"message":"no"}`}, "object not found: no"},
		{"410 deleted", responseStub{http.StatusGone, "application/json", `{"message":"archived"}`}, "object deleted: archived"},
		{"500 server error", responseStub{http.StatusInternalServerError, "application/json", `{"message":"boom"}`}, "server error: boom"},
		{"unexpected status", responseStub{http.StatusBadGateway, "text/plain", "x"}, "unexpected response (HTTP 502)"},
	}

	body := api.UpdateObjectRequest{Name: ptr("renamed")}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var captured *capturedReq
			c := newStubClient(t, tc.stub, &captured)

			res, err := c.UpdateObject(context.Background(), "sp1", "obj1", body)

			if tc.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.wantErr)
				return
			}
			require.NoError(t, err)
			require.NotNil(t, res)
		})
	}

	t.Run("request is PATCH to the object endpoint", func(t *testing.T) {
		var captured *capturedReq
		c := newStubClient(t, responseStub{http.StatusOK, "application/json", objectResponseOK}, &captured)

		_, err := c.UpdateObject(context.Background(), "sp1", "obj1", body)
		require.NoError(t, err)
		require.NotNil(t, captured)
		assert.Equal(t, http.MethodPatch, captured.Method)
		assert.Equal(t, "/v1/spaces/sp1/objects/obj1", captured.Path)
	})

	// Regression for #17: a nil Icon must be omitted so a partial update does
	// not clear the object's icon (and is not rejected as "invalid icon format").
	t.Run("omits icon field when no icon is set", func(t *testing.T) {
		var captured *capturedReq
		c := newStubClient(t, responseStub{http.StatusOK, "application/json", objectResponseOK}, &captured)

		_, err := c.UpdateObject(context.Background(), "sp1", "obj1", body)
		require.NoError(t, err)
		require.NotNil(t, captured)

		var fields map[string]json.RawMessage
		require.NoError(t, json.Unmarshal(captured.Body, &fields))
		_, hasIcon := fields["icon"]
		assert.False(t, hasIcon, "icon key must be omitted, got body: %s", captured.Body)
		assert.Equal(t, `"renamed"`, string(fields["name"]))
	})
}
