package handler

import (
	"fmt"
	"net/http"
	"strings"

	"example.com/microfrontends-and-microservices/backends/bff/internal/auth"
	"example.com/microfrontends-and-microservices/backends/bff/internal/clients/profile"
	httpcore "example.com/microfrontends-and-microservices/backends/bff/internal/http"
	"example.com/microfrontends-and-microservices/backends/bff/internal/oidcclient"
	"github.com/gin-gonic/gin"
)

type AccountHandler struct {
	profileClient profile.Client
	oidcClient    *oidcclient.Client
}

type AccountMeResponse struct {
	IsAuthenticated bool   `json:"isAuthenticated"`
	UserID          string `json:"userId"`
	Email           string `json:"email,omitempty"`
	DisplayName     string `json:"displayName,omitempty"`
	FirstName       string `json:"firstName,omitempty"`
	LastName        string `json:"lastName,omitempty"`
	Nickname        string `json:"nickname,omitempty"`
	Gender          string `json:"gender,omitempty"`
	Language        string `json:"language,omitempty"`
	Scope           string `json:"scope,omitempty"`
}

func NewAccountHandler(profileClient profile.Client, oidcClient *oidcclient.Client) *AccountHandler {
	return &AccountHandler{profileClient: profileClient, oidcClient: oidcClient}
}

func (h *AccountHandler) GetMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	me, err := h.profileClient.GetMe(c.Request.Context(), claims)
	if err != nil {
		c.Error(err)
		return
	}
	email := strings.TrimSpace(me.Email)
	if email == "" {
		email = strings.TrimSpace(claims.Email)
	}
	displayName := strings.TrimSpace(me.DisplayName)
	if displayName == "" {
		displayName = strings.TrimSpace(claims.DisplayName)
	}
	firstName := strings.TrimSpace(me.FirstName)
	if firstName == "" {
		firstName = strings.TrimSpace(claims.FirstName)
	}
	lastName := strings.TrimSpace(me.LastName)
	if lastName == "" {
		lastName = strings.TrimSpace(claims.LastName)
	}
	nickname := strings.TrimSpace(me.Nickname)
	if nickname == "" {
		nickname = strings.TrimSpace(claims.Nickname)
	}
	gender := strings.TrimSpace(me.Gender)
	if gender == "" {
		gender = strings.TrimSpace(claims.Gender)
	}
	language := strings.TrimSpace(me.Language)
	if language == "" {
		language = strings.TrimSpace(claims.Language)
	}

	// Fetch fresh info from Zitadel
	if claims.AccessToken != "" {
		userInfo, err := h.oidcClient.FetchUserInfo(c.Request.Context(), claims.AccessToken)
		if err == nil {
			if strings.TrimSpace(userInfo.Email) != "" {
				email = strings.TrimSpace(userInfo.Email)
			}
			if strings.TrimSpace(userInfo.GivenName) != "" {
				firstName = strings.TrimSpace(userInfo.GivenName)
			}
			if strings.TrimSpace(userInfo.FamilyName) != "" {
				lastName = strings.TrimSpace(userInfo.FamilyName)
			}
			if strings.TrimSpace(userInfo.Nickname) != "" {
				nickname = strings.TrimSpace(userInfo.Nickname)
			}
			if strings.TrimSpace(userInfo.Gender) != "" {
				gender = normalizeGenderFromZitadel(userInfo.Gender)
			}
			if strings.TrimSpace(userInfo.Locale) != "" {
				language = strings.TrimSpace(userInfo.Locale)
			}
			name := userInfo.Name
			if name == "" {
				name = userInfo.PreferredUsername
			}
			if strings.TrimSpace(name) != "" {
				displayName = strings.TrimSpace(name)
			}
		}
	}

	c.JSON(http.StatusOK, AccountMeResponse{
		IsAuthenticated: true,
		UserID:          me.ID,
		Email:           email,
		DisplayName:     displayName,
		FirstName:       firstName,
		LastName:        lastName,
		Nickname:        nickname,
		Gender:          gender,
		Language:        language,
		Scope:           claims.Scope,
	})
}

func (h *AccountHandler) PatchMe(c *gin.Context) {
	claims, ok := auth.ClaimsFromContext(c.Request.Context())
	if !ok {
		c.Error(httpcore.NewAPIError(http.StatusInternalServerError, "missing_claims", "missing auth claims"))
		return
	}

	var req profile.UpdateMeRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.Error(httpcore.NewAPIError(http.StatusBadRequest, "invalid_request", "invalid JSON request body"))
		return
	}

	me, err := h.profileClient.UpdateMe(c.Request.Context(), claims, req)
	if err != nil {
		c.Error(err)
		return
	}

	// Sync changes to Zitadel if authenticated
	if claims.AccessToken != "" {
		userInfo, err := h.oidcClient.FetchUserInfo(c.Request.Context(), claims.AccessToken)
		if err != nil {
			c.Error(fmt.Errorf("failed to fetch current Zitadel userinfo: %w", err))
			return
		}

		firstName := userInfo.GivenName
		if req.FirstName != nil {
			firstName = *req.FirstName
		}
		lastName := userInfo.FamilyName
		if req.LastName != nil {
			lastName = *req.LastName
		}
		displayName := userInfo.Name
		if req.DisplayName != nil {
			displayName = *req.DisplayName
		}
		// Fallbacks in case Zitadel info is empty
		if firstName == "" {
			firstName = "User"
		}
		if lastName == "" {
			lastName = "Name"
		}
		if displayName == "" {
			displayName = firstName + " " + lastName
		}

		nickname := userInfo.Nickname
		if req.Nickname != nil {
			nickname = *req.Nickname
		}

		gender := userInfo.Gender
		if req.Gender != nil {
			gender = *req.Gender
		}

		language := userInfo.Locale
		if req.Language != nil {
			language = *req.Language
		}

		zitadelReq := oidcclient.UpdateProfileRequest{
			FirstName:         firstName,
			LastName:          lastName,
			DisplayName:       displayName,
			NickName:          nickname,
			PreferredLanguage: language,
			Gender:            normalizeGenderToZitadel(gender),
		}

		err = h.oidcClient.UpdateProfile(c.Request.Context(), claims.AccessToken, zitadelReq)
		if err != nil {
			c.Error(fmt.Errorf("failed to update Zitadel profile: %w", err))
			return
		}

		// Update returned object fields so the response matches Zitadel's updated state
		me.FirstName = firstName
		me.LastName = lastName
		me.DisplayName = displayName
		me.Nickname = nickname
		me.Gender = normalizeGenderFromZitadel(normalizeGenderToZitadel(gender))
		me.Language = language
	}

	c.JSON(http.StatusOK, me)
}

func normalizeGenderToZitadel(g string) string {
	g = strings.ToUpper(strings.TrimSpace(g))
	switch g {
	case "MALE", "GENDER_MALE":
		return "GENDER_MALE"
	case "FEMALE", "GENDER_FEMALE":
		return "GENDER_FEMALE"
	case "DIVERSE", "GENDER_DIVERSE":
		return "GENDER_DIVERSE"
	default:
		return "GENDER_UNSPECIFIED"
	}
}

func normalizeGenderFromZitadel(g string) string {
	g = strings.ToUpper(strings.TrimSpace(g))
	switch g {
	case "GENDER_MALE":
		return "male"
	case "GENDER_FEMALE":
		return "female"
	case "GENDER_DIVERSE":
		return "diverse"
	default:
		lower := strings.ToLower(g)
		if lower == "male" || lower == "female" || lower == "diverse" {
			return lower
		}
		return ""
	}
}
