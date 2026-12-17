package actions

import (
	"context"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/lang"
	"app/models"
)

func SetUserFollow(ctx context.Context, targetID int64, following bool) (models.MemberRelationship, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return models.MemberRelationship{}, auth.ErrUnauthenticated
	}
	if targetID == actor.ID {
		return models.MemberRelationship{}, web.Errorf(422, "%s", lang.Text("social.self_follow"))
	}
	if following && !models.EmailAllowed(ctx, actor) {
		return models.MemberRelationship{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.MemberRelationship, error) {
		settings, err := model.Query[models.SiteSetting]().SharedLock().Find(ctx, 1)
		if err != nil {
			return models.MemberRelationship{}, err
		}
		ctx = models.WithEmailVerification(ctx, settings.RequireEmailVerification)
		sender, target, err := lockSocialPair(ctx, actor.ID, targetID)
		if err != nil {
			return models.MemberRelationship{}, err
		}
		if following && !models.EmailAllowed(ctx, &sender) {
			return models.MemberRelationship{}, web.Errorf(403, "%s", lang.Text("auth.verify_email"))
		}
		states, err := models.MemberRelationships(ctx, &sender, []models.User{target})
		if err != nil {
			return models.MemberRelationship{}, err
		}
		state := states[target.ID]
		if following && (state.Blocked || state.BlockedBy) {
			return models.MemberRelationship{}, web.Errorf(403, "%s", lang.Text("social.follow_unavailable"))
		}
		if following && !state.Following {
			follow := models.UserFollow{FollowerID: sender.ID, FollowedID: target.ID}
			if err := model.Create(ctx, &follow); err != nil {
				return models.MemberRelationship{}, err
			}
		} else if !following {
			if _, err := db.Table("user_follows").WhereEq("follower_id", sender.ID).WhereEq("followed_id", target.ID).Delete(ctx); err != nil {
				return models.MemberRelationship{}, err
			}
		}
		state.Following = following
		return state.ForUsers(ctx, &sender, target), nil
	})
}

func SetUserBlock(ctx context.Context, targetID int64, blocked bool) (models.MemberRelationship, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return models.MemberRelationship{}, auth.ErrUnauthenticated
	}
	if targetID == actor.ID {
		return models.MemberRelationship{}, web.Errorf(422, "%s", lang.Text("social.self_block"))
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.MemberRelationship, error) {
		sender, target, err := lockSocialPair(ctx, actor.ID, targetID)
		if err != nil {
			return models.MemberRelationship{}, err
		}
		states, err := models.MemberRelationships(ctx, &sender, []models.User{target})
		if err != nil {
			return models.MemberRelationship{}, err
		}
		state := states[target.ID]
		if blocked {
			if !state.Blocked {
				block := models.UserBlock{BlockerID: sender.ID, BlockedID: target.ID}
				if err := model.Create(ctx, &block); err != nil {
					return models.MemberRelationship{}, err
				}
			}
			_, err = db.Table("user_follows").WhereGroup(func(q *db.Query) *db.Query {
				return q.WhereGroup(func(q *db.Query) *db.Query {
					return q.WhereEq("follower_id", sender.ID).WhereEq("followed_id", target.ID)
				}).OrWhereGroup(func(q *db.Query) *db.Query {
					return q.WhereEq("follower_id", target.ID).WhereEq("followed_id", sender.ID)
				})
			}).Delete(ctx)
			if err != nil {
				return models.MemberRelationship{}, err
			}
			state.Following, state.FollowsYou = false, false
		} else {
			if _, err := db.Table("user_blocks").WhereEq("blocker_id", sender.ID).WhereEq("blocked_id", target.ID).Delete(ctx); err != nil {
				return models.MemberRelationship{}, err
			}
		}
		state.Blocked = blocked
		return state.ForUsers(ctx, &sender, target), nil
	})
}

func UpdateMessagePrivacy(ctx context.Context, privacy string, version int64) (models.User, error) {
	actor := models.CurrentUser(ctx)
	if actor == nil {
		return models.User{}, auth.ErrUnauthenticated
	}
	switch privacy {
	case models.MessagesEveryone, models.MessagesClosed, models.MessagesFollowing, models.MessagesMutual:
	default:
		return models.User{}, web.Errorf(422, "%s", lang.Text("social.privacy_invalid"))
	}
	return db.TransactionValueWithAttempts(ctx, 3, func(ctx context.Context) (models.User, error) {
		user, err := model.Query[models.User]().LockForUpdate().Find(ctx, actor.ID)
		if err != nil {
			return models.User{}, err
		}
		if user.PrivacyVersion != version {
			return models.User{}, web.Errorf(409, "%s", lang.Text("social.privacy_stale"))
		}
		if err := model.Update(ctx, &user, db.Values{"message_privacy": privacy, "privacy_version": user.PrivacyVersion + 1}); err != nil {
			return models.User{}, err
		}
		return user, nil
	})
}

func lockSocialPair(ctx context.Context, actorID, targetID int64) (models.User, models.User, error) {
	// All pair mutations and message delivery lock users in ID order, including absent relation rows...
	users, err := model.Query[models.User]().WhereIn("id", []int64{actorID, targetID}).OrderBy("id").LockForUpdate().Get(ctx)
	if err != nil {
		return models.User{}, models.User{}, err
	}
	var actor, target models.User
	for _, user := range users {
		if user.ID == actorID {
			actor = user
		}
		if user.ID == targetID {
			target = user
		}
	}
	if actor.ID == 0 {
		return actor, target, auth.ErrUnauthenticated
	}
	if target.ID == 0 {
		return actor, target, web.Errorf(404, "%s", lang.Text("social.member_not_found"))
	}
	return actor, target, nil
}
