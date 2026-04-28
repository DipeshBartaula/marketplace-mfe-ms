package zitadel

import "user-service/internal/user/domain"

type userinfoResponse struct {
	Sub                 string `json:"sub"`
	PreferredUsername   string `json:"preferred_username"`
	Name                string `json:"name"`
	GivenName           string `json:"given_name"`
	FamilyName          string `json:"family_name"`
	Nickname            string `json:"nickname"`
	Email               string `json:"email"`
	EmailVerified       bool   `json:"email_verified"`
	PhoneNumber         string `json:"phone_number"`
	PhoneNumberVerified bool   `json:"phone_number_verified"`
	Picture             string `json:"picture"`
}

func (u userinfoResponse) ToDomain() domain.User {
	return domain.User{
		ID:                  u.Sub,
		PreferredUsername:   u.PreferredUsername,
		Name:                u.Name,
		GivenName:           u.GivenName,
		FamilyName:          u.FamilyName,
		Nickname:            u.Nickname,
		Email:               u.Email,
		EmailVerified:       u.EmailVerified,
		PhoneNumber:         u.PhoneNumber,
		PhoneNumberVerified: u.PhoneNumberVerified,
		AvatarURL:           u.Picture,
	}
}

type userByIDResponse struct {
	User struct {
		UserID             string `json:"userId"`
		PreferredLoginName string `json:"preferredLoginName"`
		Human              *struct {
			Profile *struct {
				GivenName   string `json:"givenName"`
				FamilyName  string `json:"familyName"`
				NickName    string `json:"nickName"`
				DisplayName string `json:"displayName"`
				AvatarURL   string `json:"avatarUrl"`
			} `json:"profile"`
			Email *struct {
				Email      string `json:"email"`
				IsVerified bool   `json:"isVerified"`
			} `json:"email"`
			Phone *struct {
				Phone      string `json:"phone"`
				IsVerified bool   `json:"isVerified"`
			} `json:"phone"`
		} `json:"human"`
	} `json:"user"`
}

func (r userByIDResponse) ToDomain() domain.User {
	u := domain.User{
		ID:                r.User.UserID,
		PreferredUsername: r.User.PreferredLoginName,
	}
	if r.User.Human != nil {
		if r.User.Human.Profile != nil {
			u.GivenName = r.User.Human.Profile.GivenName
			u.FamilyName = r.User.Human.Profile.FamilyName
			u.Nickname = r.User.Human.Profile.NickName
			u.Name = r.User.Human.Profile.DisplayName
			u.AvatarURL = r.User.Human.Profile.AvatarURL
		}
		if r.User.Human.Email != nil {
			u.Email = r.User.Human.Email.Email
			u.EmailVerified = r.User.Human.Email.IsVerified
		}
		if r.User.Human.Phone != nil {
			u.PhoneNumber = r.User.Human.Phone.Phone
			u.PhoneNumberVerified = r.User.Human.Phone.IsVerified
		}
	}
	return u
}
