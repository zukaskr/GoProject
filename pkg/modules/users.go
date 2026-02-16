package modules

import "time"

type User struct {
	ID        int       `db:"id" json:"id"`
	Name      string    `db:"name" json:"name"`
	Email     string    `db:"email" json:"email"`           // 额外字段 1
	Age       int       `db:"age" json:"age"`               // 额外字段 2
	CreatedAt time.Time `db:"created_at" json:"created_at"` // 额外字段 3
}
