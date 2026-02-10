package ussdapp

import (
	"net/http/httptest"
	"testing"
    "context"
)

func TestWriteUSSDResponse(t *testing.T) {
    tests := []struct {
        name     string
        res      string
        failed   bool
        expected string
    }{
        {"CON failed", "CON", true, "CON Error\n"},
        {"CON with space failed", "CON ", true, "CON Error\n"},
        {"CON Hello failed", "CON Hello", true, "CON Error\nHello"},
        {"END failed", "END", true, "END Error\n"},
        {"Plain failed", "Hello", true, "CON Error\nHello"},
        {"UPR failed", "UPR Hello", true, "UPR Hello"},
        {"Success no prefix", "Hello", false, "CON Hello"},
        {"Success CON prefix", "CON Hello", false, "CON Hello"},
    }

    for _, tt := range tests {
        t.Run(tt.name, func(t *testing.T) {
            w := httptest.NewRecorder()
            up := &ussdPayload{data: &ussdPayloadInternal{}}
            sr := &sessionResponse{
                response:      tt.res,
                failed:        tt.failed,
                statusMessage: "Error",
            }
            err := WriteUSSDResponse(w, up, sr)
            if err != nil {
                t.Fatalf("WriteUSSDResponse failed: %v", err)
            }
            if w.Body.String() != tt.expected {
                t.Errorf("Expected %q, got %q", tt.expected, w.Body.String())
            }
        })
    }
}

func TestValidateMenuEmptyNext(t *testing.T) {
    m := &menu{
        menuName: "test",
        nextMenu: "",
    }
    err := ValidateMenu(m)
    if err != nil {
        t.Errorf("ValidateMenu failed for empty next menu: %v", err)
    }
}

func TestUpdateNextMenuEmptyNext(t *testing.T) {
    app := &UssdApp{}
    up := &ussdPayload{data: &ussdPayloadInternal{}}
    m := &menu{
        menuName: "test",
        nextMenu: "",
    }
    err := app.UpdateNextMenu(context.Background(), up, m)
    if err != nil {
        t.Errorf("UpdateNextMenu failed for empty next menu: %v", err)
    }
}

func TestPreviousMenuWithErrorSignature(t *testing.T) {
    // This is just to ensure it compiles with the new signature
    app := &UssdApp{}
    // We don't really need to run it, just ensure it compiles
    _ = app.PreviousMenuWithError
}
