package service

import (
	"context"

	v1 "grindstone/api/auth/v1"
	"grindstone/internal/biz"
)

// UpdateProfile renames the signed-in user through the user operations.
func (s *AuthService) UpdateProfile(ctx context.Context, in *v1.UpdateProfileRequest) (*v1.UserView, error) {
	p, err := s.Users.Usecase.Update(ctx, Current(ctx).Profile.ID, biz.UserPatch{Name: &in.Name}, nil)
	if err != nil {
		return nil, err
	}
	return UserView(p), nil
}
