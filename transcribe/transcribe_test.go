package transcribe

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/justintout/riverbed/config"
)

func TestNewRequiresModel(t *testing.T) {
	if _, err := New(config.Transcription{}); err == nil {
		t.Error("want an error when no model is configured")
	}
}

func TestTranscribeSendsAudioWithExtension(t *testing.T) {
	var gotAuth, gotModel, gotFilename, gotBody string
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		gotAuth = r.Header.Get("Authorization")
		if err := r.ParseMultipartForm(1 << 20); err != nil {
			t.Errorf("parse multipart: %v", err)
			return
		}
		gotModel = r.FormValue("model")
		file, header, err := r.FormFile("file")
		if err != nil {
			t.Errorf("read file part: %v", err)
			return
		}
		defer file.Close()
		gotFilename = header.Filename
		data, _ := io.ReadAll(file)
		gotBody = string(data)

		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"text":"  turn on the porch light  "}`))
	}))
	defer srv.Close()

	tr, err := New(config.Transcription{Model: "whisper-1", BaseURL: srv.URL, APIKey: "secret"})
	if err != nil {
		t.Fatal(err)
	}
	if tr.Model() != "whisper-1" {
		t.Errorf("model = %q, want whisper-1", tr.Model())
	}

	got, err := tr.Transcribe(t.Context(), strings.NewReader("opus-data"), "audio/webm;codecs=opus")
	if err != nil {
		t.Fatal(err)
	}
	if got != "turn on the porch light" {
		t.Errorf("text = %q, want trimmed transcription", got)
	}
	if gotAuth != "Bearer secret" {
		t.Errorf("authorization = %q", gotAuth)
	}
	if gotModel != "whisper-1" {
		t.Errorf("model sent = %q", gotModel)
	}
	if gotFilename != "audio.webm" {
		t.Errorf("filename sent = %q, want audio.webm", gotFilename)
	}
	if gotBody != "opus-data" {
		t.Errorf("audio body = %q", gotBody)
	}
}

func TestTranscribeRejectsUnsupportedMediaType(t *testing.T) {
	tr, err := New(config.Transcription{Model: "whisper-1", BaseURL: "http://127.0.0.1:1", APIKey: "k"})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := tr.Transcribe(t.Context(), strings.NewReader("x"), "text/plain"); err == nil {
		t.Error("want an error for a non-audio content type")
	}
	if _, err := tr.Transcribe(t.Context(), strings.NewReader("x"), ""); err == nil {
		t.Error("want an error for an empty content type")
	}
}
