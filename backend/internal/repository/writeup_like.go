package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/ctf-oj/backend/internal/domain"
)

type writeupLikeRepo struct {
	db *gorm.DB
}

func NewWriteupLikeRepository(db *gorm.DB) domain.WriteupLikeRepository {
	return &writeupLikeRepo{db: db}
}

func (r *writeupLikeRepo) Toggle(ctx context.Context, userID, writeupID uint) (bool, error) {
	var liked bool
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing domain.WriteupLike
		err := tx.Where("user_id = ? AND writeup_id = ?", userID, writeupID).First(&existing).Error
		if err == nil {
			if err := tx.Delete(&existing).Error; err != nil {
				return err
			}
			if err := tx.Model(&domain.Writeup{}).
				Where("id = ?", writeupID).
				UpdateColumn("like_count", gorm.Expr("GREATEST(like_count - 1, 0)")).Error; err != nil {
				return err
			}
			liked = false
			return nil
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if err := tx.Create(&domain.WriteupLike{UserID: userID, WriteupID: writeupID}).Error; err != nil {
			return err
		}
		if err := tx.Model(&domain.Writeup{}).
			Where("id = ?", writeupID).
			UpdateColumn("like_count", gorm.Expr("like_count + 1")).Error; err != nil {
			return err
		}
		liked = true
		return nil
	})
	return liked, err
}

func (r *writeupLikeRepo) HasLikedList(ctx context.Context, userID uint, ids []uint) (map[uint]bool, error) {
	out := make(map[uint]bool, len(ids))
	if len(ids) == 0 || userID == 0 {
		return out, nil
	}
	var likes []domain.WriteupLike
	if err := r.db.WithContext(ctx).
		Select("writeup_id").
		Where("user_id = ? AND writeup_id IN ?", userID, ids).
		Find(&likes).Error; err != nil {
		return nil, err
	}
	for _, l := range likes {
		out[l.WriteupID] = true
	}
	return out, nil
}
