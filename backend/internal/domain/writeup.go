package domain

import "time"

type Writeup struct {
	ID          uint       `gorm:"primaryKey" json:"id"`
	ChallengeID uint       `gorm:"index;not null" json:"challengeId"`
	UserID      uint       `gorm:"index;not null" json:"userId"`
	Title       string     `gorm:"size:160;not null" json:"title"`
	ContentMD   string     `gorm:"type:text;column:content_md;not null" json:"contentMd"`
	IsPublished bool       `gorm:"not null;default:true" json:"isPublished"`
	LikeCount   int        `gorm:"not null;default:0" json:"likeCount"`
	CreatedAt   time.Time  `json:"createdAt"`
	UpdatedAt   time.Time  `json:"updatedAt"`
	User        *User      `gorm:"foreignKey:UserID" json:"-"`
	Challenge   *Challenge `gorm:"foreignKey:ChallengeID" json:"-"`
}

// WriteupLike records that a user liked a writeup. Uniqueness is enforced by
// the database so concurrent toggles cannot double-count.
type WriteupLike struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"uniqueIndex:idx_writeup_like_user,priority:1;not null" json:"userId"`
	WriteupID uint      `gorm:"uniqueIndex:idx_writeup_like_user,priority:2;not null" json:"writeupId"`
	CreatedAt time.Time `json:"createdAt"`
}
