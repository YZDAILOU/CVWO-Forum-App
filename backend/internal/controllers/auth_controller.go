package controllers

import (
    "context"
    "encoding/json"
    "errors"
    "io"
    "log"
    "mime"
    "net/http"
    "regexp"
    "strings"
    "time"
    "unicode/utf8"

    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/models"
    "golang.org/x/crypto/bcrypt"
	//importing httputil custom response writer to handle JSON responses and errors
    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
)

// UserCreator describes the account-creation operation used by the handler.
type UserCreator interface {
    Create(context.Context, string, string) (models.User, error)
}

type AuthController struct {
    Users UserCreator
}

func (controller *AuthController) Register(res http.ResponseWriter, req *http.Request) {
    //check for correct content type
	mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
    if err != nil || mediaType != "application/json" {
        httputil.WriteJSON(res, http.StatusUnsupportedMediaType, map[string]string{
            "error": "Content-Type must be application/json",
        })
        return
    }

    // Registration needs very little data; cap the complete request body.
    req.Body = http.MaxBytesReader(res, req.Body, 4096)
    defer req.Body.Close()

	//input struct to hold the request body data
    var input struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }

	//decode the request body into the input struct
    decoder := json.NewDecoder(req.Body)
    decoder.DisallowUnknownFields()

    if err := decoder.Decode(&input); err != nil {
        httputil.WriteInvalidBody(res, err)
        return
    }

    // Reject a second JSON value or any non-whitespace trailing data.
    var extra any
    if err := decoder.Decode(&extra); err != io.EOF {
        httputil.WriteInvalidBody(res, err)
        return
    }

	//checking for correct username format using regex (Prevents SQL injection or Cross-site scripting attacks)
	var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)
    input.Username = strings.ToLower(strings.TrimSpace(input.Username))
    if !usernamePattern.MatchString(input.Username) {
        httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
            "error": "Username must contain 3-30 lowercase letters, digits, or underscores",
        })
        return
    }

    // Check password length and whitespace.
    if utf8.RuneCountInString(input.Password) < 8 || len(input.Password) > 72 ||
        strings.TrimSpace(input.Password) == "" {
        httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
            "error": "Password must have at least 8 characters, at most 72 UTF-8 bytes, and not be all whitespace",
        })
        return
    }

	//Hashing the password using bcrypt before storing it in the database
    passwordHash, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
    if err != nil {
        log.Print("Registration: password hashing failed")
        httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
            "error": "Could not create account",
        })
        return
    }

    ctx, cancel := context.WithTimeout(req.Context(), 5*time.Second)
    defer cancel()

	//Calling the Create method in the model to trigger the sql insert query to insert the user into the database
    user, err := controller.Users.Create(ctx, input.Username, string(passwordHash))
    if errors.Is(err, models.ErrUsernameTaken) {
		//Create in model checks for duplicate username and returns ErrUsernameTaken error, which is handled here to return a 409 Conflict response
        httputil.WriteJSON(res, http.StatusConflict, map[string]string{
            "error": "Username is already taken",
        })
        return
    }
	//handling any other errors that may occur during the user creation process
    if err != nil {
        log.Printf("Registration database error: %v", err)
        httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
            "error": "Could not create account",
        })
        return
    }

	//returning a 201 Created response with the newly created user data in JSON format
    httputil.WriteJSON(res, http.StatusCreated, map[string]any{"user": user})
}