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
    "github.com/jackc/pgx/v5"
    "github.com/golang-jwt/jwt/v5"
	//importing httputil custom response writer to handle JSON responses and errors
    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/httputil"
    "github.com/YZDAILOU/CVWO-Forum-App/backend/internal/middleware"
)

// UserCreator describes the account-creation operation used by the handler.
type UserCreator interface {
    Create(context.Context, string, string) (models.User, error)
    FindByUsername(context.Context, string) (models.UserCredentials, error)
}

type AuthController struct {
    Users UserCreator
    JWTKey        []byte
    SecureCookies bool
}

var usernamePattern = regexp.MustCompile(`^[a-z0-9_]{3,30}$`)

//Register handles user registration requests. It validates the input, hashes the password, and creates a new user in the database.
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

//login handles user login requests. It validates the input, checks the credentials, and returns a success response if valid.
func (controller *AuthController) Login(res http.ResponseWriter, req *http.Request) {
    res.Header().Set("Cache-Control", "no-store")

    mediaType, _, err := mime.ParseMediaType(req.Header.Get("Content-Type"))
    if err != nil || mediaType != "application/json" {
        httputil.WriteJSON(res, http.StatusUnsupportedMediaType, map[string]string{
            "error": "Content-Type must be application/json",
        })
        return
    }

    req.Body = http.MaxBytesReader(res, req.Body, 4096)
    defer req.Body.Close()

    var input struct {
        Username string `json:"username"`
        Password string `json:"password"`
    }
    decoder := json.NewDecoder(req.Body)
    decoder.DisallowUnknownFields()

    if err := decoder.Decode(&input); err != nil {
        httputil.WriteInvalidBody(res, err)
        return
    }
    var extra any
    if err := decoder.Decode(&extra); err != io.EOF {
        httputil.WriteInvalidBody(res, err)
        return
    }

    input.Username = strings.ToLower(strings.TrimSpace(input.Username))
    if !usernamePattern.MatchString(input.Username) || input.Password == "" || len(input.Password) > 72 {
        httputil.WriteJSON(res, http.StatusBadRequest, map[string]string{
            "error": "Provide a valid username and a nonempty password of at most 72 UTF-8 bytes",
        })
        return
    }

    ctx, cancel := context.WithTimeout(req.Context(), 10*time.Second)
    defer cancel()

    //check if user exists in the database
    credentials, err := controller.Users.FindByUsername(ctx, input.Username)
    if errors.Is(err, pgx.ErrNoRows) {
        httputil.WriteInvalidCredentials(res)
        return
    }
    if err != nil {
        log.Printf("Login user lookup failed: %v", err)
        httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
            "error": "Could not log in",
        })
        return
    }

    //If user exist, compare the provided password with the stored hash using bcrypt
    err = bcrypt.CompareHashAndPassword([]byte(credentials.PasswordHash), []byte(input.Password))
    //password mismatch
    if errors.Is(err, bcrypt.ErrMismatchedHashAndPassword) {
        httputil.WriteInvalidCredentials(res)
        return
    }
    if err != nil {
        log.Print("Login failed: stored password hash could not be verified")
        httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
            "error": "Could not log in",
        })
        return
    }
    //After succesful login, create the JWT token and sign it with the secret key. Then set the JWT token in a cookie and return a success response.
    const accessTokenLifetime = 15 * time.Minute
    now := time.Now().UTC()
    expiresAt := now.Add(accessTokenLifetime)

    claims := jwt.RegisteredClaims{
        Subject:   credentials.User.ID,
        Issuer:    middleware.JWTIssuer,
        Audience:  jwt.ClaimStrings{middleware.JWTAudience},
        IssuedAt:  jwt.NewNumericDate(now),
        ExpiresAt: jwt.NewNumericDate(expiresAt),
    }

    token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)
    tokenString, err := token.SignedString(controller.JWTKey)

    if err != nil {
        log.Print("Login: token signing failed")
        httputil.WriteJSON(res, http.StatusInternalServerError, map[string]string{
            "error": "Could not log in",
        })
        return
    }

    //set the JWT token in a cookie
    http.SetCookie(res, &http.Cookie{
        Name:     middleware.CookieName,
        Value:    tokenString,
        Path:     "/",
        HttpOnly: true,
        Secure:   controller.SecureCookies,
        SameSite: http.SameSiteLaxMode,
        MaxAge:   int(accessTokenLifetime / time.Second),
        Expires:  expiresAt,
    })

    httputil.WriteJSON(res, http.StatusOK, map[string]any{
        "user": credentials.User,
    })
}

// Me demonstrates identity obtained from a verified JWT, without a DB lookup. (commented out for now)
// func (c *AuthController) Me(w http.ResponseWriter, r *http.Request) {
//     id, ok := middleware.UserID(r.Context())
//     if !ok {
//         httputil.WriteJSON(w, http.StatusUnauthorized, map[string]string{
//             "error": "Authentication required",
//         })
//         return
//     }
//     httputil.WriteJSON(w, http.StatusOK, map[string]string{"user_id": id})
// }