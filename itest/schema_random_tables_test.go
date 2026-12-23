package itest

import (
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

var _ = time.UTC
var _ uuid.UUID

type Rand0V0 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *int16                    `orm:"size_"`
	F1 *orm.JSON[map[string]int] `orm:"order"`
	F2 orm.JSON[map[string]int]  `orm:"desc"`
	F3 *time.Time                `orm:"HOSP"`
	F4 time.Time                 `orm:"note"`
}

func (Rand0V0) TableName() string { return "orm_rand_0" }

type Rand0V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *int16                    `orm:"size_"`
	F1 *orm.JSON[map[string]int] `orm:"order"`
	F2 orm.JSON[map[string]int]  `orm:"desc"`
	F3 *time.Time                `orm:"HOSP"`
	F4 time.Time                 `orm:"note"`
	F5 *int64                    `orm:"สถานะ,comment='a ? $1 @b'"`
	F6 uint32                    `orm:"x,index=ri0_1_idx"`
	F7 *bool                     `orm:"row"`
	F8 *int16                    `orm:"Mixed"`
}

func (Rand0V1) TableName() string { return "orm_rand_0" }

type Rand0V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *int16                    `orm:"size_"`
	F1 *orm.JSON[map[string]int] `orm:"order"`
	F2 orm.JSON[map[string]int]  `orm:"desc"`
	F3 *time.Time                `orm:"HOSP,index=ri0_2_idx"`
	F4 time.Time                 `orm:"note"`
	F5 *int64                    `orm:"สถานะ,comment='a ? $1 @b',index=ri0_2_idx"`
	F6 uint32                    `orm:"x,index=ri0_1_idx"`
	F7 *bool                     `orm:"row"`
	F8 *int16                    `orm:"Mixed"`
	F9 *uint32                   `orm:"type_"`
}

func (Rand0V2) TableName() string { return "orm_rand_0" }

type Rand0V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  *int16                    `orm:"size_,index=ri0_3_idx"`
	F1  *orm.JSON[map[string]int] `orm:"order"`
	F2  orm.JSON[map[string]int]  `orm:"desc"`
	F3  *time.Time                `orm:"HOSP,index=ri0_2_idx"`
	F4  time.Time                 `orm:"note"`
	F5  *int64                    `orm:"สถานะ,comment='a ? $1 @b',index=ri0_2_idx"`
	F6  uint32                    `orm:"x,index=ri0_1_idx"`
	F7  *bool                     `orm:"row,index=ri0_3_idx"`
	F8  *int16                    `orm:"Mixed"`
	F9  *uint32                   `orm:"type_"`
	F10 *time.Time                `orm:"from_date"`
	F11 *int32                    `orm:"rank,default=7,index=ri0_3_idx:desc"`
	F12 *orm.Date                 `orm:"primary"`
	F13 bool                      `orm:"count,default=true"`
}

func (Rand0V3) TableName() string { return "orm_rand_0" }

type Rand1V0 struct {
	ID int64
	F0 int16         `orm:"default_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย,index=ri1_0_idx"`
	F1 int64         `orm:"type_"`
	F2 *bool         `orm:"note,default=false,index=ri1_0_idx:desc"`
	F3 orm.TimeOfDay `db:"index" orm:"index=ri1_0_idx"`
}

func (Rand1V0) TableName() string { return "orm_rand_1" }

type Rand1V1 struct {
	ID int64
	F0 int16          `orm:"default_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย,index=ri1_0_idx,index=ri1_1_idx"`
	F1 int64          `orm:"type_"`
	F2 *bool          `orm:"note,default=false,index=ri1_0_idx:desc"`
	F3 orm.TimeOfDay  `db:"index" orm:"index=ri1_0_idx,index=ri1_1_idx:desc"`
	F4 float64        `orm:"Mixed,default=1.5"`
	F5 bool           `orm:"primary,default=true"`
	F6 *orm.Date      `orm:"สถานะ"`
	F7 *orm.TimeOfDay `orm:"select,index=ri1_1_idx"`
}

func (Rand1V1) TableName() string { return "orm_rand_1" }

type Rand1V2 struct {
	ID  int64
	F0  int16                     `orm:"default_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย,index=ri1_0_idx,index=ri1_1_idx,index=ri1_2_idx"`
	F1  int64                     `orm:"type_"`
	F2  *bool                     `orm:"note,default=false,index=ri1_0_idx:desc,index=ri1_2_idx"`
	F3  orm.TimeOfDay             `db:"index" orm:"index=ri1_0_idx,index=ri1_1_idx:desc"`
	F4  float64                   `orm:"Mixed,default=1.5"`
	F5  bool                      `orm:"primary,default=true"`
	F6  *orm.Date                 `orm:"สถานะ,index=ri1_2_idx"`
	F7  *orm.TimeOfDay            `orm:"select,index=ri1_1_idx"`
	F8  *orm.Date                 `orm:"check,comment=ชื่อ: ไทย"`
	F9  *orm.JSON[map[string]int] `orm:"desc"`
	F10 float64                   `orm:"ชื่อ_ไทย,default=1.5"`
}

func (Rand1V2) TableName() string { return "orm_rand_1" }

type Rand1V3 struct {
	ID  int64
	F0  int16                     `orm:"default_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย,index=ri1_0_idx,index=ri1_1_idx,index=ri1_2_idx"`
	F1  int64                     `orm:"type_"`
	F2  *bool                     `orm:"note,default=false,index=ri1_0_idx:desc,index=ri1_2_idx"`
	F3  orm.TimeOfDay             `db:"index" orm:"index=ri1_0_idx,index=ri1_1_idx:desc"`
	F4  float64                   `orm:"Mixed,default=1.5"`
	F5  bool                      `orm:"primary,default=true"`
	F6  *orm.Date                 `orm:"สถานะ,index=ri1_2_idx"`
	F7  *orm.TimeOfDay            `orm:"select,index=ri1_1_idx"`
	F8  *orm.Date                 `orm:"check,comment=ชื่อ: ไทย,index=ri1_3_idx"`
	F9  *orm.JSON[map[string]int] `orm:"desc"`
	F10 float64                   `orm:"ชื่อ_ไทย,default=1.5"`
	F11 int64                     `orm:"from_date"`
	F12 bool                      `orm:"x,default=false,index=ri1_3_idx"`
	F13 *orm.Date                 `orm:"key"`
}

func (Rand1V3) TableName() string { return "orm_rand_1" }

type Rand2V0 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 float64                  `orm:"count"`
	F1 orm.JSON[map[string]int] `db:"index"`
	F2 []byte                   `orm:"Mixed"`
}

func (Rand2V0) TableName() string { return "orm_rand_2" }

type Rand2V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 float64                   `orm:"count"`
	F1 orm.JSON[map[string]int]  `db:"index"`
	F2 []byte                    `orm:"Mixed"`
	F3 *orm.JSON[map[string]int] `orm:"values"`
	F4 string                    `orm:"type_,size=20,oneof='it''s' 'x,y',default='it''s',index=ri2_1_idx"`
	F5 int64                     `orm:"check,comment='it''s, ok'"`
}

func (Rand2V1) TableName() string { return "orm_rand_2" }

type Rand2V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 float64                   `orm:"count"`
	F1 orm.JSON[map[string]int]  `db:"index"`
	F2 []byte                    `orm:"Mixed"`
	F3 *orm.JSON[map[string]int] `orm:"values"`
	F4 string                    `orm:"type_,size=20,oneof='it''s' 'x,y',default='it''s',index=ri2_1_idx"`
	F5 int64                     `orm:"check,comment='it''s, ok'"`
	F6 string                    `orm:"HOSP,size=20,index=ri2_2_idx:desc"`
	F7 *time.Time                `orm:"order,index=ri2_2_idx"`
}

func (Rand2V2) TableName() string { return "orm_rand_2" }

type Rand2V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 float64                   `orm:"count"`
	F1 orm.JSON[map[string]int]  `db:"index"`
	F2 []byte                    `orm:"Mixed"`
	F3 *orm.JSON[map[string]int] `orm:"values"`
	F4 string                    `orm:"type_,size=20,oneof='it''s' 'x,y',default='it''s',index=ri2_1_idx"`
	F5 int64                     `orm:"check,comment='it''s, ok'"`
	F6 string                    `orm:"HOSP,size=20,index=ri2_2_idx:desc"`
	F7 *time.Time                `orm:"order,index=ri2_2_idx"`
	F8 bool                      `orm:"x,default=true"`
}

func (Rand2V3) TableName() string { return "orm_rand_2" }

type Rand3V0 struct {
	ID uuid.UUID
	F0 int32  `orm:"a1,comment='it''s, ok',index=ri3_0_idx"`
	F1 []byte `orm:"key,comment=50% x; -- y"`
}

func (Rand3V0) TableName() string { return "orm_rand_ตาราง3" }

type Rand3V1 struct {
	ID uuid.UUID
	F0 int32                     `orm:"a1,comment='it''s, ok',index=ri3_0_idx"`
	F1 []byte                    `orm:"key,comment=50% x; -- y"`
	F2 *orm.JSON[map[string]int] `orm:"row"`
}

func (Rand3V1) TableName() string { return "orm_rand_ตาราง3" }

type Rand3V2 struct {
	ID uuid.UUID
	F0 int32                     `orm:"a1,comment='it''s, ok',index=ri3_0_idx,index=ri3_2_idx:desc"`
	F1 []byte                    `orm:"key,comment=50% x; -- y"`
	F2 *orm.JSON[map[string]int] `orm:"row"`
	F3 string                    `orm:"from_date,size=20,oneof='ก' 'ข ค',default='ก'"`
	F4 string                    `orm:"size_,size=20,default='a b',index=ri3_2_idx:desc"`
}

func (Rand3V2) TableName() string { return "orm_rand_ตาราง3" }

type Rand3V3 struct {
	ID uuid.UUID
	F0 int32                     `orm:"a1,comment='it''s, ok',index=ri3_0_idx,index=ri3_2_idx:desc"`
	F1 []byte                    `orm:"key,comment=50% x; -- y"`
	F2 *orm.JSON[map[string]int] `orm:"row"`
	F3 string                    `orm:"from_date,size=20,oneof='ก' 'ข ค',default='ก'"`
	F4 string                    `orm:"size_,size=20,default='a b',index=ri3_2_idx:desc"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
	F6 int32                     `orm:"สถานะ,comment='a ? $1 @b'"`
	F7 *time.Time                `orm:"default_"`
	F8 *time.Time                `orm:"x"`
}

func (Rand3V3) TableName() string { return "orm_rand_ตาราง3" }

type Rand4V0 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 orm.Date `orm:"สถานะ"`
	F1 *uint32  `orm:"row,comment=ชื่อ: ไทย,index=ri4_0_idx"`
	F2 int16    `orm:"default_,default=0,index=ri4_0_idx"`
	F3 int64    `orm:"Mixed,comment='it''s, ok'"`
	F4 uint32   `orm:"a1,comment=ชื่อ: ไทย,index=ri4_0_idx"`
}

func (Rand4V0) TableName() string { return "orm_rand_4" }

type Rand4V1 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 orm.Date `orm:"สถานะ"`
	F1 *uint32  `orm:"row,comment=ชื่อ: ไทย,index=ri4_0_idx"`
	F2 int16    `orm:"default_,default=0,index=ri4_0_idx"`
	F3 int64    `orm:"Mixed,comment='it''s, ok'"`
	F4 uint32   `orm:"a1,comment=ชื่อ: ไทย,index=ri4_0_idx,index=ri4_1_idx"`
	F5 float64  `orm:"count"`
	F6 int32    `orm:"name,oneof=1 2 -3,default=2,index=ri4_1_idx"`
	F7 *int64   `orm:"limit,index=ri4_1_idx"`
}

func (Rand4V1) TableName() string { return "orm_rand_4" }

type Rand4V2 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  orm.Date       `orm:"สถานะ"`
	F1  *uint32        `orm:"row,comment=ชื่อ: ไทย,index=ri4_0_idx,index=ri4_2_idx"`
	F2  int16          `orm:"default_,default=0,index=ri4_0_idx"`
	F3  int64          `orm:"Mixed,comment='it''s, ok'"`
	F4  uint32         `orm:"a1,comment=ชื่อ: ไทย,index=ri4_0_idx,index=ri4_1_idx"`
	F5  float64        `orm:"count"`
	F6  int32          `orm:"name,oneof=1 2 -3,default=2,index=ri4_1_idx"`
	F7  *int64         `orm:"limit,index=ri4_1_idx"`
	F8  *orm.Date      `orm:"x,index=ri4_2_idx"`
	F9  *uint32        `orm:"from_date"`
	F10 *bool          `orm:"type_"`
	F11 *orm.TimeOfDay `db:"index"`
}

func (Rand4V2) TableName() string { return "orm_rand_4" }

type Rand4V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  orm.Date                  `orm:"สถานะ"`
	F1  *uint32                   `orm:"row,comment=ชื่อ: ไทย,index=ri4_0_idx,index=ri4_2_idx"`
	F2  int16                     `orm:"default_,default=0,index=ri4_0_idx"`
	F3  int64                     `orm:"Mixed,comment='it''s, ok',index=ri4_3_idx:desc"`
	F4  uint32                    `orm:"a1,comment=ชื่อ: ไทย,index=ri4_0_idx,index=ri4_1_idx"`
	F5  float64                   `orm:"count"`
	F6  int32                     `orm:"name,oneof=1 2 -3,default=2,index=ri4_1_idx"`
	F7  *int64                    `orm:"limit,index=ri4_1_idx,index=ri4_3_idx"`
	F8  *orm.Date                 `orm:"x,index=ri4_2_idx"`
	F9  *uint32                   `orm:"from_date"`
	F10 *bool                     `orm:"type_,index=ri4_3_idx:desc"`
	F11 *orm.TimeOfDay            `db:"index"`
	F12 *orm.JSON[map[string]int] `orm:"check"`
	F13 bool                      `orm:"HOSP,default=true,comment=ชื่อ: ไทย"`
}

func (Rand4V3) TableName() string { return "orm_rand_4" }

type Rand5V0 struct {
	ID int64
	F0 time.Time  `orm:"ชื่อ_ไทย"`
	F1 *int64     `orm:"default_,index=ri5_0_idx:desc"`
	F2 *time.Time `orm:"limit,index=ri5_0_idx"`
}

func (Rand5V0) TableName() string { return "orm_rand order5" }

type Rand5V1 struct {
	ID int64
	F0 time.Time      `orm:"ชื่อ_ไทย"`
	F1 *int64         `orm:"default_,index=ri5_0_idx:desc"`
	F2 *time.Time     `orm:"limit,index=ri5_0_idx,index=ri5_1_idx"`
	F3 *orm.TimeOfDay `orm:"user,index=ri5_1_idx"`
}

func (Rand5V1) TableName() string { return "orm_rand order5" }

type Rand5V2 struct {
	ID int64
	F0 time.Time      `orm:"ชื่อ_ไทย"`
	F1 *int64         `orm:"default_,index=ri5_0_idx:desc"`
	F2 *time.Time     `orm:"limit,index=ri5_0_idx,index=ri5_1_idx"`
	F3 *orm.TimeOfDay `orm:"user,index=ri5_1_idx"`
	F4 *time.Time     `orm:"key"`
	F5 bool           `orm:"a1"`
	F6 *uuid.UUID     `orm:"type_"`
}

func (Rand5V2) TableName() string { return "orm_rand order5" }

type Rand5V3 struct {
	ID int64
	F0 time.Time      `orm:"ชื่อ_ไทย"`
	F1 *int64         `orm:"default_,index=ri5_0_idx:desc"`
	F2 *time.Time     `orm:"limit,index=ri5_0_idx,index=ri5_1_idx"`
	F3 *orm.TimeOfDay `orm:"user,index=ri5_1_idx,index=ri5_3_idx"`
	F4 *time.Time     `orm:"key"`
	F5 bool           `orm:"a1"`
	F6 *uuid.UUID     `orm:"type_"`
	F7 *bool          `orm:"row,default=true"`
}

func (Rand5V3) TableName() string { return "orm_rand order5" }

type Rand6V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 int16     `orm:"HOSP,default=-5,index=ri6_0_idx:desc"`
	F1 string    `orm:"select,size=100,comment=50% x; -- y,index=ri6_0_idx"`
	F2 *float64  `orm:"user,default=1.5"`
	F3 *int64    `orm:"group,comment='a ? $1 @b'"`
	F4 uuid.UUID `orm:"row"`
}

func (Rand6V0) TableName() string { return "orm_rand_6" }

type Rand6V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 int16      `orm:"HOSP,default=-5,index=ri6_0_idx:desc"`
	F1 string     `orm:"select,size=100,comment=50% x; -- y,index=ri6_0_idx"`
	F2 *float64   `orm:"user,default=1.5"`
	F3 *int64     `orm:"group,comment='a ? $1 @b'"`
	F4 uuid.UUID  `orm:"row,index=ri6_1_idx"`
	F5 *uuid.UUID `orm:"desc,index=ri6_1_idx"`
}

func (Rand6V1) TableName() string { return "orm_rand_6" }

type Rand6V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 int16      `orm:"HOSP,default=-5,index=ri6_0_idx:desc"`
	F1 string     `orm:"select,size=100,comment=50% x; -- y,index=ri6_0_idx"`
	F2 *float64   `orm:"user,default=1.5"`
	F3 *int64     `orm:"group,comment='a ? $1 @b'"`
	F4 uuid.UUID  `orm:"row,index=ri6_1_idx,index=ri6_2_idx:desc"`
	F5 *uuid.UUID `orm:"desc,index=ri6_1_idx"`
	F6 float64    `orm:"values"`
	F7 int16      `orm:"name,default=0"`
	F8 *uuid.UUID `orm:"from_date"`
	F9 int32      `orm:"key,index=ri6_2_idx"`
}

func (Rand6V2) TableName() string { return "orm_rand_6" }

type Rand6V3 struct {
	Ka  string     `orm:"pk,size=10"`
	Kb  int32      `orm:"pk"`
	F0  int16      `orm:"HOSP,default=-5,index=ri6_0_idx:desc"`
	F1  string     `orm:"select,size=100,comment=50% x; -- y,index=ri6_0_idx"`
	F2  *float64   `orm:"user,default=1.5"`
	F3  *int64     `orm:"group,comment='a ? $1 @b',index=ri6_3_idx:desc"`
	F4  uuid.UUID  `orm:"row,index=ri6_1_idx,index=ri6_2_idx:desc"`
	F5  *uuid.UUID `orm:"desc,index=ri6_1_idx"`
	F6  float64    `orm:"values"`
	F7  int16      `orm:"name,default=0,index=ri6_3_idx"`
	F8  *uuid.UUID `orm:"from_date"`
	F9  int32      `orm:"key,index=ri6_2_idx"`
	F10 *uuid.UUID `orm:"check,comment=50% x; -- y,index=ri6_3_idx"`
}

func (Rand6V3) TableName() string { return "orm_rand_6" }

type Rand7V0 struct {
	ID int64
	F0 int64     `orm:"order,index=ri7_0_idx"`
	F1 *int64    `orm:"group,index=ri7_0_idx:desc"`
	F2 []byte    `orm:"default_,comment='it''s, ok'"`
	F3 time.Time `orm:"x"`
	F4 string    `orm:"rank,enum='ก' 'ข ค',default='ก',comment='a ? $1 @b'"`
}

func (Rand7V0) TableName() string { return "orm_rand_ตาราง7" }

type Rand7V1 struct {
	ID int64
	F0 int64      `orm:"order,index=ri7_0_idx,index=ri7_1_idx"`
	F1 *int64     `orm:"group,index=ri7_0_idx:desc"`
	F2 []byte     `orm:"default_,comment='it''s, ok'"`
	F3 time.Time  `orm:"x"`
	F4 string     `orm:"rank,enum='ก' 'ข ค',default='ก',comment='a ? $1 @b'"`
	F5 *uuid.UUID `orm:"values"`
	F6 string     `orm:"type_,size=20,oneof='ก' 'ข ค',default='ก'"`
	F7 *uint32    `orm:"HOSP"`
}

func (Rand7V1) TableName() string { return "orm_rand_ตาราง7" }

type Rand7V2 struct {
	ID int64
	F0 int64      `orm:"order,index=ri7_0_idx,index=ri7_1_idx"`
	F1 *int64     `orm:"group,index=ri7_0_idx:desc,index=ri7_2_idx"`
	F2 []byte     `orm:"default_,comment='it''s, ok'"`
	F3 time.Time  `orm:"x,index=ri7_2_idx:desc"`
	F4 string     `orm:"rank,enum='ก' 'ข ค',default='ก',comment='a ? $1 @b'"`
	F5 *uuid.UUID `orm:"values"`
	F6 string     `orm:"type_,size=20,oneof='ก' 'ข ค',default='ก'"`
	F7 *uint32    `orm:"HOSP"`
	F8 *int32     `orm:"ชื่อ_ไทย,default=0"`
	F9 uint32     `orm:"key"`
}

func (Rand7V2) TableName() string { return "orm_rand_ตาราง7" }

type Rand7V3 struct {
	ID  int64
	F0  int64      `orm:"order,index=ri7_0_idx,index=ri7_1_idx,index=ri7_3_idx"`
	F1  *int64     `orm:"group,index=ri7_0_idx:desc,index=ri7_2_idx"`
	F2  []byte     `orm:"default_,comment='it''s, ok'"`
	F3  time.Time  `orm:"x,index=ri7_2_idx:desc,index=ri7_3_idx"`
	F4  string     `orm:"rank,enum='ก' 'ข ค',default='ก',comment='a ? $1 @b'"`
	F5  *uuid.UUID `orm:"values"`
	F6  string     `orm:"type_,size=20,oneof='ก' 'ข ค',default='ก',index=ri7_3_idx"`
	F7  *uint32    `orm:"HOSP"`
	F8  *int32     `orm:"ชื่อ_ไทย,default=0"`
	F9  uint32     `orm:"key"`
	F10 *uuid.UUID `orm:"limit"`
	F11 *time.Time `orm:"name"`
	F12 int16      `orm:"Mixed"`
}

func (Rand7V3) TableName() string { return "orm_rand_ตาราง7" }

type Rand8V0 struct {
	ID int64
	F0 *float64  `orm:"a1"`
	F1 uuid.UUID `orm:"row"`
}

func (Rand8V0) TableName() string { return "orm_rand_8" }

type Rand8V1 struct {
	ID int64
	F0 *float64  `orm:"a1"`
	F1 uuid.UUID `orm:"row"`
	F2 int64     `orm:"key,index=ri8_1_idx:desc"`
}

func (Rand8V1) TableName() string { return "orm_rand_8" }

type Rand8V2 struct {
	ID int64
	F0 *float64                  `orm:"a1"`
	F1 uuid.UUID                 `orm:"row,index=ri8_2_idx:desc"`
	F2 int64                     `orm:"key,index=ri8_1_idx:desc"`
	F3 *orm.TimeOfDay            `db:"index" orm:"index=ri8_2_idx"`
	F4 *orm.JSON[map[string]int] `orm:"check,comment='a ? $1 @b'"`
	F5 int16                     `orm:"primary,default=7,comment='a ? $1 @b',index=ri8_2_idx"`
}

func (Rand8V2) TableName() string { return "orm_rand_8" }

type Rand8V3 struct {
	ID int64
	F0 *float64                  `orm:"a1"`
	F1 uuid.UUID                 `orm:"row,index=ri8_2_idx:desc,index=ri8_3_idx"`
	F2 int64                     `orm:"key,index=ri8_1_idx:desc,index=ri8_3_idx"`
	F3 *orm.TimeOfDay            `db:"index" orm:"index=ri8_2_idx"`
	F4 *orm.JSON[map[string]int] `orm:"check,comment='a ? $1 @b'"`
	F5 int16                     `orm:"primary,default=7,comment='a ? $1 @b',index=ri8_2_idx"`
	F6 *bool                     `orm:"type_,comment=50% x; -- y,index=ri8_3_idx"`
}

func (Rand8V3) TableName() string { return "orm_rand_8" }

type Rand9V0 struct {
	ID uuid.UUID
	F0 *int32                   `orm:"HOSP"`
	F1 int16                    `orm:"default_"`
	F2 *int64                   `orm:"user,comment='a ? $1 @b'"`
	F3 orm.JSON[map[string]int] `orm:"size_"`
}

func (Rand9V0) TableName() string { return "orm_rand_9" }

type Rand9V1 struct {
	ID uuid.UUID
	F0 *int32                   `orm:"HOSP,index=ri9_1_idx"`
	F1 int16                    `orm:"default_"`
	F2 *int64                   `orm:"user,comment='a ? $1 @b',index=ri9_1_idx"`
	F3 orm.JSON[map[string]int] `orm:"size_"`
	F4 *int32                   `orm:"group,comment=ชื่อ: ไทย"`
	F5 *orm.Date                `orm:"count"`
	F6 bool                     `orm:"limit"`
	F7 *float64                 `orm:"check"`
}

func (Rand9V1) TableName() string { return "orm_rand_9" }

type Rand9V2 struct {
	ID  uuid.UUID
	F0  *int32                   `orm:"HOSP,index=ri9_1_idx"`
	F1  int16                    `orm:"default_,index=ri9_2_idx:desc"`
	F2  *int64                   `orm:"user,comment='a ? $1 @b',index=ri9_1_idx"`
	F3  orm.JSON[map[string]int] `orm:"size_"`
	F4  *int32                   `orm:"group,comment=ชื่อ: ไทย,index=ri9_2_idx"`
	F5  *orm.Date                `orm:"count"`
	F6  bool                     `orm:"limit"`
	F7  *float64                 `orm:"check"`
	F8  float64                  `orm:"select"`
	F9  string                   `orm:"ชื่อ_ไทย,size=20"`
	F10 int16                    `orm:"from_date,default=-5,index=ri9_2_idx:desc"`
}

func (Rand9V2) TableName() string { return "orm_rand_9" }

type Rand9V3 struct {
	ID  uuid.UUID
	F0  *int32                   `orm:"HOSP,index=ri9_1_idx"`
	F1  int16                    `orm:"default_,index=ri9_2_idx:desc"`
	F2  *int64                   `orm:"user,comment='a ? $1 @b',index=ri9_1_idx"`
	F3  orm.JSON[map[string]int] `orm:"size_"`
	F4  *int32                   `orm:"group,comment=ชื่อ: ไทย,index=ri9_2_idx"`
	F5  *orm.Date                `orm:"count,index=ri9_3_idx"`
	F6  bool                     `orm:"limit"`
	F7  *float64                 `orm:"check"`
	F8  float64                  `orm:"select"`
	F9  string                   `orm:"ชื่อ_ไทย,size=20"`
	F10 int16                    `orm:"from_date,default=-5,index=ri9_2_idx:desc"`
	F11 *uint32                  `orm:"Mixed"`
	F12 int64                    `orm:"note"`
}

func (Rand9V3) TableName() string { return "orm_rand_9" }

type Rand10V0 struct {
	ID int64
	F0 *int16 `orm:"order,default=7,index=ri10_0_idx"`
	F1 *int32 `orm:"count,index=ri10_0_idx"`
	F2 int32  `orm:"Mixed,index=ri10_0_idx:desc"`
}

func (Rand10V0) TableName() string { return "orm_rand_Mixed10" }

type Rand10V1 struct {
	ID int64
	F0 *int16  `orm:"order,default=7,index=ri10_0_idx"`
	F1 *int32  `orm:"count,index=ri10_0_idx"`
	F2 int32   `orm:"Mixed,index=ri10_0_idx:desc,index=ri10_1_idx"`
	F3 string  `orm:"type_,size=50,oneof='ก' 'ข ค',default='ก'"`
	F4 *uint32 `orm:"desc"`
	F5 int32   `orm:"x"`
}

func (Rand10V1) TableName() string { return "orm_rand_Mixed10" }

type Rand10V2 struct {
	ID int64
	F0 *int16  `orm:"order,default=7,index=ri10_0_idx"`
	F1 *int32  `orm:"count,index=ri10_0_idx"`
	F2 int32   `orm:"Mixed,index=ri10_0_idx:desc,index=ri10_1_idx"`
	F3 string  `orm:"type_,size=50,oneof='ก' 'ข ค',default='ก'"`
	F4 *uint32 `orm:"desc"`
	F5 int32   `orm:"x"`
	F6 *int64  `orm:"user"`
}

func (Rand10V2) TableName() string { return "orm_rand_Mixed10" }

type Rand10V3 struct {
	ID  int64
	F0  *int16     `orm:"order,default=7,index=ri10_0_idx"`
	F1  *int32     `orm:"count,index=ri10_0_idx"`
	F2  int32      `orm:"Mixed,index=ri10_0_idx:desc,index=ri10_1_idx"`
	F3  string     `orm:"type_,size=50,oneof='ก' 'ข ค',default='ก'"`
	F4  *uint32    `orm:"desc"`
	F5  int32      `orm:"x"`
	F6  *int64     `orm:"user"`
	F7  float64    `orm:"primary"`
	F8  *int16     `orm:"a1,index=ri10_3_idx"`
	F9  *uuid.UUID `orm:"note"`
	F10 float64    `orm:"name,comment=50% x; -- y"`
}

func (Rand10V3) TableName() string { return "orm_rand_Mixed10" }

type Rand11V0 struct {
	ID int64
	F0 orm.Date                  `orm:"key,index=ri11_0_idx:desc"`
	F1 *uuid.UUID                `orm:"user"`
	F2 *orm.JSON[map[string]int] `orm:"note"`
}

func (Rand11V0) TableName() string { return "orm_rand_11" }

type Rand11V1 struct {
	ID int64
	F0 orm.Date                  `orm:"key,index=ri11_0_idx:desc,index=ri11_1_idx"`
	F1 *uuid.UUID                `orm:"user"`
	F2 *orm.JSON[map[string]int] `orm:"note"`
	F3 uint32                    `orm:"from_date,comment=50% x; -- y"`
	F4 bool                      `orm:"group,default=true"`
}

func (Rand11V1) TableName() string { return "orm_rand_11" }

type Rand11V2 struct {
	ID int64
	F0 orm.Date                  `orm:"key,index=ri11_0_idx:desc,index=ri11_1_idx"`
	F1 *uuid.UUID                `orm:"user"`
	F2 *orm.JSON[map[string]int] `orm:"note"`
	F3 uint32                    `orm:"from_date,comment=50% x; -- y,index=ri11_2_idx"`
	F4 bool                      `orm:"group,default=true"`
	F5 *orm.TimeOfDay            `orm:"check,index=ri11_2_idx"`
	F6 string                    `orm:"values,size=50,comment=ชื่อ: ไทย,index=ri11_2_idx:desc"`
	F7 *time.Time                `orm:"x"`
	F8 float64                   `orm:"order,default=-0.25"`
}

func (Rand11V2) TableName() string { return "orm_rand_11" }

type Rand11V3 struct {
	ID  int64
	F0  orm.Date                  `orm:"key,index=ri11_0_idx:desc,index=ri11_1_idx"`
	F1  *uuid.UUID                `orm:"user"`
	F2  *orm.JSON[map[string]int] `orm:"note"`
	F3  uint32                    `orm:"from_date,comment=50% x; -- y,index=ri11_2_idx"`
	F4  bool                      `orm:"group,default=true"`
	F5  *orm.TimeOfDay            `orm:"check,index=ri11_2_idx,index=ri11_3_idx"`
	F6  string                    `orm:"values,size=50,comment=ชื่อ: ไทย,index=ri11_2_idx:desc"`
	F7  *time.Time                `orm:"x,index=ri11_3_idx"`
	F8  float64                   `orm:"order,default=-0.25"`
	F9  *orm.TimeOfDay            `orm:"Mixed,comment='a ? $1 @b'"`
	F10 *time.Time                `orm:"default_,comment='it''s, ok',index=ri11_3_idx"`
	F11 *int32                    `orm:"name,oneof=1 2 -3,default=2,comment=50% x; -- y"`
}

func (Rand11V3) TableName() string { return "orm_rand_11" }

type Rand12V0 struct {
	ID int64
	F0 orm.Date `orm:"size_"`
	F1 *int32   `orm:"HOSP,oneof=1 2 -3,default=2,index=ri12_0_idx"`
}

func (Rand12V0) TableName() string { return "orm_rand order12" }

type Rand12V1 struct {
	ID int64
	F0 orm.Date   `orm:"size_"`
	F1 *int32     `orm:"HOSP,oneof=1 2 -3,default=2,index=ri12_0_idx"`
	F2 *uuid.UUID `orm:"rank,comment='it''s, ok',unique=ri12_1_idx"`
	F3 *int32     `orm:"note,default=0"`
}

func (Rand12V1) TableName() string { return "orm_rand order12" }

type Rand12V2 struct {
	ID int64
	F0 orm.Date                  `orm:"size_"`
	F1 *int32                    `orm:"HOSP,oneof=1 2 -3,default=2,index=ri12_0_idx"`
	F2 *uuid.UUID                `orm:"rank,comment='it''s, ok',unique=ri12_1_idx,index=ri12_2_idx:desc"`
	F3 *int32                    `orm:"note,default=0"`
	F4 *orm.JSON[map[string]int] `orm:"from_date"`
	F5 int32                     `orm:"key"`
	F6 *orm.Date                 `orm:"a1"`
	F7 int64                     `orm:"type_,index=ri12_2_idx"`
}

func (Rand12V2) TableName() string { return "orm_rand order12" }

type Rand12V3 struct {
	ID  int64
	F0  orm.Date                  `orm:"size_"`
	F1  *int32                    `orm:"HOSP,oneof=1 2 -3,default=2,index=ri12_0_idx"`
	F2  *uuid.UUID                `orm:"rank,comment='it''s, ok',unique=ri12_1_idx,index=ri12_2_idx:desc"`
	F3  *int32                    `orm:"note,default=0"`
	F4  *orm.JSON[map[string]int] `orm:"from_date"`
	F5  int32                     `orm:"key"`
	F6  *orm.Date                 `orm:"a1"`
	F7  int64                     `orm:"type_,index=ri12_2_idx,index=ri12_3_idx"`
	F8  string                    `orm:"desc,size=20,oneof='it''s' 'x,y',default='it''s',comment=50% x; -- y"`
	F9  *orm.Date                 `orm:"group"`
	F10 float64                   `orm:"x,default=-0.25"`
}

func (Rand12V3) TableName() string { return "orm_rand order12" }

type Rand13V0 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 int64         `orm:"rank,index=ri13_0_idx"`
	F1 orm.TimeOfDay `orm:"user"`
}

func (Rand13V0) TableName() string { return "orm_rand_13" }

type Rand13V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"rank,index=ri13_0_idx"`
	F1 orm.TimeOfDay             `orm:"user"`
	F2 *float64                  `orm:"HOSP"`
	F3 int16                     `db:"index" orm:"comment=50% x; -- y,index=ri13_1_idx:desc"`
	F4 *uuid.UUID                `orm:"name,index=ri13_1_idx:desc"`
	F5 *orm.JSON[map[string]int] `orm:"default_"`
}

func (Rand13V1) TableName() string { return "orm_rand_13" }

type Rand13V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"rank,index=ri13_0_idx"`
	F1 orm.TimeOfDay             `orm:"user"`
	F2 *float64                  `orm:"HOSP"`
	F3 int16                     `db:"index" orm:"comment=50% x; -- y,index=ri13_1_idx:desc"`
	F4 *uuid.UUID                `orm:"name,index=ri13_1_idx:desc,index=ri13_2_idx:desc"`
	F5 *orm.JSON[map[string]int] `orm:"default_"`
	F6 *time.Time                `orm:"primary,comment='it''s, ok'"`
}

func (Rand13V2) TableName() string { return "orm_rand_13" }

type Rand13V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  int64                     `orm:"rank,index=ri13_0_idx"`
	F1  orm.TimeOfDay             `orm:"user"`
	F2  *float64                  `orm:"HOSP"`
	F3  int16                     `db:"index" orm:"comment=50% x; -- y,index=ri13_1_idx:desc"`
	F4  *uuid.UUID                `orm:"name,index=ri13_1_idx:desc,index=ri13_2_idx:desc"`
	F5  *orm.JSON[map[string]int] `orm:"default_"`
	F6  *time.Time                `orm:"primary,comment='it''s, ok'"`
	F7  float64                   `orm:"ชื่อ_ไทย"`
	F8  int32                     `orm:"desc,default=-5,comment=50% x; -- y"`
	F9  int64                     `orm:"values"`
	F10 bool                      `orm:"check"`
}

func (Rand13V3) TableName() string { return "orm_rand_13" }

type Rand14V0 struct {
	ID uuid.UUID
	F0 float64                  `orm:"สถานะ"`
	F1 orm.JSON[map[string]int] `orm:"select"`
	F2 *orm.Date                `orm:"type_"`
	F3 *time.Time               `orm:"group,comment='a ? $1 @b'"`
	F4 *uuid.UUID               `orm:"note,comment=50% x; -- y,index=ri14_0_idx"`
}

func (Rand14V0) TableName() string { return "orm_rand_ตาราง14" }

type Rand14V1 struct {
	ID uuid.UUID
	F0 float64                  `orm:"สถานะ"`
	F1 orm.JSON[map[string]int] `orm:"select"`
	F2 *orm.Date                `orm:"type_,index=ri14_1_idx"`
	F3 *time.Time               `orm:"group,comment='a ? $1 @b'"`
	F4 *uuid.UUID               `orm:"note,comment=50% x; -- y,index=ri14_0_idx"`
	F5 *orm.TimeOfDay           `orm:"order"`
}

func (Rand14V1) TableName() string { return "orm_rand_ตาราง14" }

type Rand14V2 struct {
	ID uuid.UUID
	F0 float64                  `orm:"สถานะ"`
	F1 orm.JSON[map[string]int] `orm:"select"`
	F2 *orm.Date                `orm:"type_,index=ri14_1_idx"`
	F3 *time.Time               `orm:"group,comment='a ? $1 @b'"`
	F4 *uuid.UUID               `orm:"note,comment=50% x; -- y,index=ri14_0_idx"`
	F5 *orm.TimeOfDay           `orm:"order,index=ri14_2_idx:desc"`
	F6 *string                  `orm:"key,size=50"`
	F7 bool                     `orm:"rank,default=false"`
	F8 *time.Time               `orm:"a1,comment=ชื่อ: ไทย"`
}

func (Rand14V2) TableName() string { return "orm_rand_ตาราง14" }

type Rand14V3 struct {
	ID  uuid.UUID
	F0  float64                  `orm:"สถานะ"`
	F1  orm.JSON[map[string]int] `orm:"select"`
	F2  *orm.Date                `orm:"type_,index=ri14_1_idx"`
	F3  *time.Time               `orm:"group,comment='a ? $1 @b'"`
	F4  *uuid.UUID               `orm:"note,comment=50% x; -- y,index=ri14_0_idx"`
	F5  *orm.TimeOfDay           `orm:"order,index=ri14_2_idx:desc,index=ri14_3_idx"`
	F6  *string                  `orm:"key,size=50"`
	F7  bool                     `orm:"rank,default=false"`
	F8  *time.Time               `orm:"a1,comment=ชื่อ: ไทย"`
	F9  string                   `orm:"Mixed,size=50,oneof='it''s' 'x,y',default='it''s'"`
	F10 *float64                 `orm:"values,default=-0.25"`
	F11 uint32                   `orm:"from_date"`
}

func (Rand14V3) TableName() string { return "orm_rand_ตาราง14" }

type Rand15V0 struct {
	ID int64
	F0 orm.Date                  `orm:"size_,comment=50% x; -- y"`
	F1 *orm.JSON[map[string]int] `orm:"order"`
	F2 uint32                    `orm:"check"`
	F3 time.Time                 `orm:"count,index=ri15_0_idx"`
}

func (Rand15V0) TableName() string { return "orm_rand_15" }

type Rand15V1 struct {
	ID int64
	F0 orm.Date                  `orm:"size_,comment=50% x; -- y"`
	F1 *orm.JSON[map[string]int] `orm:"order"`
	F2 uint32                    `orm:"check"`
	F3 time.Time                 `orm:"count,index=ri15_0_idx"`
	F4 *string                   `db:"index" orm:"size=50"`
	F5 *orm.Date                 `orm:"row"`
	F6 string                    `orm:"rank,enum='it''s' 'x,y',default='it''s'"`
	F7 *string                   `orm:"desc,size=20,oneof='it''s' 'x,y',default='it''s'"`
}

func (Rand15V1) TableName() string { return "orm_rand_15" }

type Rand15V2 struct {
	ID  int64
	F0  orm.Date                  `orm:"size_,comment=50% x; -- y"`
	F1  *orm.JSON[map[string]int] `orm:"order"`
	F2  uint32                    `orm:"check"`
	F3  time.Time                 `orm:"count,index=ri15_0_idx"`
	F4  *string                   `db:"index" orm:"size=50"`
	F5  *orm.Date                 `orm:"row"`
	F6  string                    `orm:"rank,enum='it''s' 'x,y',default='it''s'"`
	F7  *string                   `orm:"desc,size=20,oneof='it''s' 'x,y',default='it''s'"`
	F8  int64                     `orm:"name"`
	F9  *orm.Date                 `orm:"a1"`
	F10 int64                     `orm:"type_"`
	F11 *int64                    `orm:"default_,index=ri15_2_idx"`
}

func (Rand15V2) TableName() string { return "orm_rand_15" }

type Rand15V3 struct {
	ID  int64
	F0  orm.Date                  `orm:"size_,comment=50% x; -- y"`
	F1  *orm.JSON[map[string]int] `orm:"order"`
	F2  uint32                    `orm:"check"`
	F3  time.Time                 `orm:"count,index=ri15_0_idx"`
	F4  *string                   `db:"index" orm:"size=50"`
	F5  *orm.Date                 `orm:"row"`
	F6  string                    `orm:"rank,enum='it''s' 'x,y',default='it''s'"`
	F7  *string                   `orm:"desc,size=20,oneof='it''s' 'x,y',default='it''s'"`
	F8  int64                     `orm:"name"`
	F9  *orm.Date                 `orm:"a1,index=ri15_3_idx"`
	F10 int64                     `orm:"type_,index=ri15_3_idx"`
	F11 *int64                    `orm:"default_,index=ri15_2_idx"`
	F12 *bool                     `orm:"user"`
	F13 int64                     `orm:"Mixed"`
}

func (Rand15V3) TableName() string { return "orm_rand_15" }

var randTables = [][]randModel{
	{randStep([]Rand0V0{{Ka: "k0", Kb: 1, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F2: orm.NewJSON(map[string]int{"a": 1}), F3: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 475138000, time.UTC))), F4: time.Date(1991, 3, 4, 5, 6, 7, 578816000, time.UTC)}, {Ka: "k0", Kb: 2, F0: new(int16(0)), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F2: orm.NewJSON(map[string]int{"a": 0}), F3: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 78248000, time.UTC))), F4: time.Date(1996, 3, 4, 5, 6, 7, 218693000, time.UTC)}, {Ka: "k0", Kb: 3, F0: new(int16(32767)), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F2: orm.NewJSON(map[string]int{"a": 1}), F4: time.Date(2031, 3, 4, 5, 6, 7, 586093000, time.UTC)}}), randStep([]Rand0V1{{Ka: "k1", Kb: 1, F0: new(int16(0)), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F2: orm.NewJSON(map[string]int{"a": 1}), F4: time.Date(1992, 3, 4, 5, 6, 7, 656929000, time.UTC), F6: 4294967295, F8: new(int16(0))}, {Ka: "k1", Kb: 2, F2: orm.NewJSON(map[string]int{"a": 2}), F3: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 167651000, time.UTC))), F4: time.Date(1975, 3, 4, 5, 6, 7, 708734000, time.UTC), F5: new(int64(0)), F6: 4294967295, F7: new(bool(true)), F8: new(int16(32767))}, {Ka: "k1", Kb: 3, F2: orm.NewJSON(map[string]int{"a": 8}), F4: time.Date(2002, 3, 4, 5, 6, 7, 981768000, time.UTC), F5: new(int64(0)), F6: 0, F7: new(bool(false)), F8: new(int16(0))}}), randStep([]Rand0V2{{Ka: "k2", Kb: 1, F2: orm.NewJSON(map[string]int{"a": 7}), F4: time.Date(1988, 3, 4, 5, 6, 7, 681836000, time.UTC), F5: new(int64(9223372036854775807)), F6: 0, F7: new(bool(false)), F8: new(int16(0)), F9: new(uint32(4294967295))}, {Ka: "k2", Kb: 2, F0: new(int16(0)), F2: orm.NewJSON(map[string]int{"a": 8}), F3: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 805574000, time.UTC))), F4: time.Date(1972, 3, 4, 5, 6, 7, 400939000, time.UTC), F5: new(int64(-9223372036854775808)), F6: 4294967295, F7: new(bool(true)), F8: new(int16(32767)), F9: new(uint32(4294967295))}, {Ka: "k2", Kb: 3, F0: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 1}), F4: time.Date(1994, 3, 4, 5, 6, 7, 26546000, time.UTC), F5: new(int64(0)), F6: 0, F7: new(bool(false)), F9: new(uint32(4294967295))}}), randStep([]Rand0V3{{Ka: "k3", Kb: 1, F0: new(int16(32767)), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F2: orm.NewJSON(map[string]int{"a": 1}), F3: new(time.Time(time.Date(1978, 3, 4, 5, 6, 7, 532899000, time.UTC))), F4: time.Date(2012, 3, 4, 5, 6, 7, 541955000, time.UTC), F6: 0, F8: new(int16(-32768)), F11: new(int32(-6)), F12: new(orm.Date(orm.NewDate(2066, 2, 3))), F13: false}, {Ka: "k3", Kb: 2, F0: new(int16(-32768)), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F2: orm.NewJSON(map[string]int{"a": 7}), F3: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 918200000, time.UTC))), F4: time.Date(2022, 3, 4, 5, 6, 7, 73771000, time.UTC), F6: 0, F7: new(bool(true)), F9: new(uint32(4294967295)), F10: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 836362000, time.UTC))), F13: false}, {Ka: "k3", Kb: 3, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F2: orm.NewJSON(map[string]int{"a": 0}), F3: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 391147000, time.UTC))), F4: time.Date(1998, 3, 4, 5, 6, 7, 817381000, time.UTC), F5: new(int64(5)), F6: 0, F7: new(bool(false)), F9: new(uint32(0)), F12: new(orm.Date(orm.NewDate(2083, 2, 5))), F13: true}})},
	{randStep([]Rand1V0{{F0: -3, F1: 5, F3: orm.TimeOfDay{Hour: 16, Microsecond: 9}}, {F0: 1, F1: 9223372036854775807, F2: new(bool(false)), F3: orm.TimeOfDay{Hour: 7, Microsecond: 0}}, {F0: -3, F1: 0, F3: orm.TimeOfDay{Hour: 9, Microsecond: 3}}}), randStep([]Rand1V1{{F0: 1, F1: 9223372036854775807, F2: new(bool(false)), F3: orm.TimeOfDay{Hour: 15, Microsecond: 5}, F4: 1.5, F5: false}, {F0: -3, F1: -9223372036854775808, F2: new(bool(true)), F3: orm.TimeOfDay{Hour: 21, Microsecond: 1}, F4: 1.5, F5: true, F6: new(orm.Date(orm.NewDate(1948, 2, 12)))}, {F0: 1, F1: 0, F3: orm.TimeOfDay{Hour: 15, Microsecond: 4}, F4: 1e+300, F5: true}}), randStep([]Rand1V2{{F0: 1, F1: 5, F2: new(bool(true)), F3: orm.TimeOfDay{Hour: 21, Microsecond: 9}, F4: 0, F5: false, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 5})), F10: -2.25}, {F0: -3, F1: -9223372036854775808, F2: new(bool(true)), F3: orm.TimeOfDay{Hour: 5, Microsecond: 8}, F4: 1e+300, F5: true, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 7})), F8: new(orm.Date(orm.NewDate(1992, 2, 3))), F10: 1.5}, {F0: 2, F1: 5, F2: new(bool(true)), F3: orm.TimeOfDay{Hour: 13, Microsecond: 9}, F4: 0, F5: true, F6: new(orm.Date(orm.NewDate(1954, 2, 18))), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 4})), F10: 1e+300}}), randStep([]Rand1V3{{F0: 1, F1: 9223372036854775807, F3: orm.TimeOfDay{Hour: 1, Microsecond: 0}, F4: -2.25, F5: false, F8: new(orm.Date(orm.NewDate(2095, 2, 16))), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F10: -2.25, F11: 0, F12: false}, {F0: 2, F1: 9223372036854775807, F2: new(bool(false)), F3: orm.TimeOfDay{Hour: 19, Microsecond: 1}, F4: -2.25, F5: true, F8: new(orm.Date(orm.NewDate(1931, 2, 7))), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F10: 0, F11: 5, F12: true, F13: new(orm.Date(orm.NewDate(1937, 2, 25)))}, {F0: 2, F1: -9223372036854775808, F2: new(bool(false)), F3: orm.TimeOfDay{Hour: 20, Microsecond: 3}, F4: 1.5, F5: true, F6: new(orm.Date(orm.NewDate(2082, 2, 16))), F8: new(orm.Date(orm.NewDate(1985, 2, 21))), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F10: 1.5, F11: 0, F12: false}})},
	{randStep([]Rand2V0{{Ka: "k0", Kb: 1, F0: 1.5, F1: orm.NewJSON(map[string]int{"a": 9}), F2: []byte{0, 255, 44}}, {Ka: "k0", Kb: 2, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 7}), F2: []byte{0, 255, 79}}, {Ka: "k0", Kb: 3, F0: 1.5, F1: orm.NewJSON(map[string]int{"a": 0}), F2: []byte{0, 255, 138}}}), randStep([]Rand2V1{{Ka: "k1", Kb: 1, F0: 0, F1: orm.NewJSON(map[string]int{"a": 1}), F2: []byte{0, 255, 124}, F4: "it's", F5: 0}, {Ka: "k1", Kb: 2, F0: 1.5, F1: orm.NewJSON(map[string]int{"a": 6}), F2: []byte{0, 255, 4}, F4: "x,y", F5: 5}, {Ka: "k1", Kb: 3, F0: 1e+300, F1: orm.NewJSON(map[string]int{"a": 0}), F2: []byte{0, 255, 255}, F4: "x,y", F5: 9223372036854775807}}), randStep([]Rand2V2{{Ka: "k2", Kb: 1, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 0}), F2: []byte{0, 255, 59}, F4: "it's", F5: 9223372036854775807, F6: "it's", F7: new(time.Time(time.Date(1990, 3, 4, 5, 6, 7, 326934000, time.UTC)))}, {Ka: "k2", Kb: 2, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 6}), F2: []byte{0, 255, 57}, F4: "x,y", F5: 0, F6: "6", F7: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 537561000, time.UTC)))}, {Ka: "k2", Kb: 3, F0: 0, F1: orm.NewJSON(map[string]int{"a": 7}), F2: []byte{0, 255, 111}, F3: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F4: "it's", F5: -9223372036854775808, F6: "", F7: new(time.Time(time.Date(2026, 3, 4, 5, 6, 7, 195605000, time.UTC)))}}), randStep([]Rand2V3{{Ka: "k3", Kb: 1, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 0}), F2: []byte{0, 255, 118}, F3: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F4: "it's", F5: 5, F6: "A", F8: true}, {Ka: "k3", Kb: 2, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 7}), F2: []byte{0, 255, 73}, F4: "it's", F5: 5, F6: "ก ไก่", F7: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 753983000, time.UTC))), F8: false}, {Ka: "k3", Kb: 3, F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 8}), F2: []byte{0, 255, 194}, F3: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F4: "x,y", F5: -9223372036854775808, F6: "", F7: new(time.Time(time.Date(1998, 3, 4, 5, 6, 7, 832786000, time.UTC))), F8: true}})},
	{randStep([]Rand3V0{{ID: uuid.NewV7(), F0: 0, F1: []byte{0, 255, 211}}, {ID: uuid.NewV7(), F0: 3, F1: []byte{0, 255, 59}}, {ID: uuid.NewV7(), F0: -1, F1: []byte{0, 255, 178}}}), randStep([]Rand3V1{{ID: uuid.NewV7(), F0: 5, F1: []byte{0, 255, 160}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {ID: uuid.NewV7(), F0: 2, F1: []byte{0, 255, 69}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5})))}, {ID: uuid.NewV7(), F0: -3, F1: []byte{0, 255, 82}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}}), randStep([]Rand3V2{{ID: uuid.NewV7(), F0: 0, F1: []byte{0, 255, 211}, F3: "ก", F4: "A"}, {ID: uuid.NewV7(), F0: 3, F1: []byte{0, 255, 151}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F3: "ก", F4: "38"}, {ID: uuid.NewV7(), F0: -2, F1: []byte{0, 255, 155}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F3: "ก", F4: "a "}}), randStep([]Rand3V3{{ID: uuid.NewV7(), F0: -6, F1: []byte{0, 255, 4}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F3: "ข ค", F4: "it's", F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: -7, F7: new(time.Time(time.Date(2027, 3, 4, 5, 6, 7, 94384000, time.UTC))), F8: new(time.Time(time.Date(2017, 3, 4, 5, 6, 7, 635615000, time.UTC)))}, {ID: uuid.NewV7(), F0: 3, F1: []byte{0, 255, 225}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F3: "ก", F4: "", F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F6: 0, F8: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 963020000, time.UTC)))}, {ID: uuid.NewV7(), F0: 4, F1: []byte{0, 255, 160}, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F3: "ข ค", F4: "ก ไก่", F6: 7}})},
	{randStep([]Rand4V0{{Ka: "k0", Kb: 1, F0: orm.NewDate(1966, 2, 20), F1: new(uint32(4294967295)), F2: -32768, F3: -9223372036854775808, F4: 4294967295}, {Ka: "k0", Kb: 2, F0: orm.NewDate(1996, 2, 14), F2: 32767, F3: 5, F4: 4294967295}, {Ka: "k0", Kb: 3, F0: orm.NewDate(2025, 2, 10), F1: new(uint32(0)), F2: -32768, F3: 5, F4: 4294967295}}), randStep([]Rand4V1{{Ka: "k1", Kb: 1, F0: orm.NewDate(2045, 2, 20), F2: 0, F3: 9223372036854775807, F4: 4294967295, F5: 1e+300, F6: 1, F7: new(int64(0))}, {Ka: "k1", Kb: 2, F0: orm.NewDate(1947, 2, 19), F2: 32767, F3: 9223372036854775807, F4: 0, F5: 1e+300, F6: 2}, {Ka: "k1", Kb: 3, F0: orm.NewDate(2072, 2, 22), F2: 32767, F3: 0, F4: 0, F5: 0, F6: 2}}), randStep([]Rand4V2{{Ka: "k2", Kb: 1, F0: orm.NewDate(2094, 2, 10), F1: new(uint32(0)), F2: 0, F3: 0, F4: 0, F5: -2.25, F6: 1, F7: new(int64(5)), F8: new(orm.Date(orm.NewDate(2043, 2, 14))), F10: new(bool(false))}, {Ka: "k2", Kb: 2, F0: orm.NewDate(1987, 2, 26), F2: 0, F3: 5, F4: 4294967295, F5: 1e+300, F6: 1, F7: new(int64(-9223372036854775808)), F8: new(orm.Date(orm.NewDate(1917, 2, 22))), F10: new(bool(false))}, {Ka: "k2", Kb: 3, F0: orm.NewDate(2008, 2, 11), F2: 32767, F3: 5, F4: 0, F5: 1.5, F6: 1, F7: new(int64(-9223372036854775808)), F9: new(uint32(4294967295)), F10: new(bool(true))}}), randStep([]Rand4V3{{Ka: "k3", Kb: 1, F0: orm.NewDate(2049, 2, 9), F1: new(uint32(0)), F2: 32767, F3: 0, F4: 4294967295, F5: 1e+300, F6: 2, F9: new(uint32(4294967295)), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 0})), F12: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F13: false}, {Ka: "k3", Kb: 2, F0: orm.NewDate(1980, 2, 23), F1: new(uint32(0)), F2: 32767, F3: 5, F4: 0, F5: -2.25, F6: -3, F10: new(bool(true)), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 8})), F12: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F13: true}, {Ka: "k3", Kb: 3, F0: orm.NewDate(1906, 2, 3), F2: 32767, F3: -9223372036854775808, F4: 4294967295, F5: 1e+300, F6: 2, F7: new(int64(5)), F9: new(uint32(4294967295)), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 0})), F13: false}})},
	{randStep([]Rand5V0{{F0: time.Date(2018, 3, 4, 5, 6, 7, 217342000, time.UTC), F1: new(int64(0)), F2: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 914707000, time.UTC)))}, {F0: time.Date(1975, 3, 4, 5, 6, 7, 919167000, time.UTC), F1: new(int64(0)), F2: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 231145000, time.UTC)))}, {F0: time.Date(2011, 3, 4, 5, 6, 7, 355464000, time.UTC)}}), randStep([]Rand5V1{{F0: time.Date(2000, 3, 4, 5, 6, 7, 155017000, time.UTC), F1: new(int64(-9223372036854775808))}, {F0: time.Date(2035, 3, 4, 5, 6, 7, 447020000, time.UTC), F2: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 298199000, time.UTC))), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 3}))}, {F0: time.Date(2010, 3, 4, 5, 6, 7, 493529000, time.UTC), F1: new(int64(0))}}), randStep([]Rand5V2{{F0: time.Date(2033, 3, 4, 5, 6, 7, 901806000, time.UTC), F1: new(int64(9223372036854775807)), F5: false, F6: new(uuid.UUID(uuid.NewV7()))}, {F0: time.Date(2008, 3, 4, 5, 6, 7, 577650000, time.UTC), F1: new(int64(9223372036854775807)), F5: false, F6: new(uuid.UUID(uuid.NewV7()))}, {F0: time.Date(1999, 3, 4, 5, 6, 7, 546063000, time.UTC), F4: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 629376000, time.UTC))), F5: true}}), randStep([]Rand5V3{{F0: time.Date(2026, 3, 4, 5, 6, 7, 75014000, time.UTC), F1: new(int64(9223372036854775807)), F4: new(time.Time(time.Date(1981, 3, 4, 5, 6, 7, 821143000, time.UTC))), F5: false, F6: new(uuid.UUID(uuid.NewV7()))}, {F0: time.Date(2032, 3, 4, 5, 6, 7, 719141000, time.UTC), F1: new(int64(0)), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 0})), F4: new(time.Time(time.Date(2015, 3, 4, 5, 6, 7, 135078000, time.UTC))), F5: true, F7: new(bool(true))}, {F0: time.Date(2009, 3, 4, 5, 6, 7, 185642000, time.UTC), F1: new(int64(9223372036854775807)), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 8})), F4: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 986457000, time.UTC))), F5: true, F6: new(uuid.UUID(uuid.NewV7())), F7: new(bool(true))}})},
	{randStep([]Rand6V0{{Ka: "k0", Kb: 1, F0: -32768, F1: "36", F2: new(float64(0)), F4: uuid.NewV7()}, {Ka: "k0", Kb: 2, F0: -32768, F1: "a ", F2: new(float64(1.5)), F3: new(int64(-9223372036854775808)), F4: uuid.NewV7()}, {Ka: "k0", Kb: 3, F0: 0, F1: "A", F2: new(float64(1.5)), F3: new(int64(9223372036854775807)), F4: uuid.NewV7()}}), randStep([]Rand6V1{{Ka: "k1", Kb: 1, F0: -32768, F1: "a ", F2: new(float64(1e+300)), F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 2, F0: 0, F1: "ก ไก่", F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 3, F0: -32768, F1: "\\", F3: new(int64(5)), F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand6V2{{Ka: "k2", Kb: 1, F0: -32768, F1: "it's", F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7())), F6: 1.5, F7: 32767, F9: 7}, {Ka: "k2", Kb: 2, F0: 0, F1: "ก ไก่", F2: new(float64(1e+300)), F3: new(int64(-9223372036854775808)), F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7())), F6: -2.25, F7: -32768, F9: -2}, {Ka: "k2", Kb: 3, F0: 32767, F1: "a ", F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7())), F6: 1e+300, F7: 32767, F9: -5}}), randStep([]Rand6V3{{Ka: "k3", Kb: 1, F0: 32767, F1: "a", F3: new(int64(9223372036854775807)), F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7())), F6: 0, F7: 32767, F8: new(uuid.UUID(uuid.NewV7())), F9: -6, F10: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k3", Kb: 2, F0: 0, F1: "a ", F2: new(float64(-2.25)), F3: new(int64(-9223372036854775808)), F4: uuid.NewV7(), F6: 0, F7: -32768, F9: -7}, {Ka: "k3", Kb: 3, F0: 32767, F1: "a ", F2: new(float64(-2.25)), F3: new(int64(9223372036854775807)), F4: uuid.NewV7(), F5: new(uuid.UUID(uuid.NewV7())), F6: 1e+300, F7: 0, F8: new(uuid.UUID(uuid.NewV7())), F9: -4}})},
	{randStep([]Rand7V0{{F0: 0, F1: new(int64(5)), F2: []byte{0, 255, 155}, F3: time.Date(2031, 3, 4, 5, 6, 7, 240563000, time.UTC), F4: "ก"}, {F0: -9223372036854775808, F2: []byte{0, 255, 223}, F3: time.Date(2007, 3, 4, 5, 6, 7, 514359000, time.UTC), F4: "ข ค"}, {F0: 9223372036854775807, F1: new(int64(5)), F2: []byte{0, 255, 173}, F3: time.Date(2005, 3, 4, 5, 6, 7, 632946000, time.UTC), F4: "ข ค"}}), randStep([]Rand7V1{{F0: 0, F1: new(int64(9223372036854775807)), F2: []byte{0, 255, 234}, F3: time.Date(2018, 3, 4, 5, 6, 7, 648873000, time.UTC), F4: "ก", F6: "ก", F7: new(uint32(0))}, {F0: 9223372036854775807, F2: []byte{0, 255, 241}, F3: time.Date(2015, 3, 4, 5, 6, 7, 635418000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ข ค"}, {F0: -9223372036854775808, F1: new(int64(5)), F2: []byte{0, 255, 155}, F3: time.Date(1982, 3, 4, 5, 6, 7, 913270000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ข ค", F7: new(uint32(0))}}), randStep([]Rand7V2{{F0: 0, F1: new(int64(-9223372036854775808)), F2: []byte{0, 255, 231}, F3: time.Date(1976, 3, 4, 5, 6, 7, 143930000, time.UTC), F4: "ก", F6: "ก", F7: new(uint32(0)), F9: 4294967295}, {F0: 0, F2: []byte{0, 255, 199}, F3: time.Date(1995, 3, 4, 5, 6, 7, 343443000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ข ค", F9: 0}, {F0: -9223372036854775808, F1: new(int64(5)), F2: []byte{0, 255, 236}, F3: time.Date(1992, 3, 4, 5, 6, 7, 446112000, time.UTC), F4: "ก", F6: "ก", F7: new(uint32(4294967295)), F8: new(int32(2)), F9: 4294967295}}), randStep([]Rand7V3{{F0: 9223372036854775807, F1: new(int64(-9223372036854775808)), F2: []byte{0, 255, 64}, F3: time.Date(1988, 3, 4, 5, 6, 7, 899221000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ก", F7: new(uint32(4294967295)), F9: 0, F10: new(uuid.UUID(uuid.NewV7())), F11: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 53784000, time.UTC))), F12: 32767}, {F0: 0, F2: []byte{0, 255, 60}, F3: time.Date(2018, 3, 4, 5, 6, 7, 625908000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ก", F7: new(uint32(4294967295)), F8: new(int32(7)), F9: 4294967295, F12: -32768}, {F0: 0, F1: new(int64(-9223372036854775808)), F2: []byte{0, 255, 84}, F3: time.Date(1994, 3, 4, 5, 6, 7, 344153000, time.UTC), F4: "ข ค", F5: new(uuid.UUID(uuid.NewV7())), F6: "ก", F7: new(uint32(0)), F9: 0, F10: new(uuid.UUID(uuid.NewV7())), F11: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 391627000, time.UTC))), F12: -32768}})},
	{randStep([]Rand8V0{{F1: uuid.NewV7()}, {F0: new(float64(0)), F1: uuid.NewV7()}, {F0: new(float64(0)), F1: uuid.NewV7()}}), randStep([]Rand8V1{{F1: uuid.NewV7(), F2: -9223372036854775808}, {F0: new(float64(1.5)), F1: uuid.NewV7(), F2: -9223372036854775808}, {F0: new(float64(1e+300)), F1: uuid.NewV7(), F2: 5}}), randStep([]Rand8V2{{F0: new(float64(-2.25)), F1: uuid.NewV7(), F2: -9223372036854775808, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 5})), F5: 32767}, {F0: new(float64(0)), F1: uuid.NewV7(), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 4})), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F5: 0}, {F0: new(float64(1.5)), F1: uuid.NewV7(), F2: -9223372036854775808, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F5: 32767}}), randStep([]Rand8V3{{F0: new(float64(1e+300)), F1: uuid.NewV7(), F2: 5, F5: 0}, {F1: uuid.NewV7(), F2: 5, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 5})), F5: 32767}, {F0: new(float64(1.5)), F1: uuid.NewV7(), F2: 5, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 8})), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F5: 32767, F6: new(bool(true))}})},
	{randStep([]Rand9V0{{ID: uuid.NewV7(), F1: 0, F2: new(int64(0)), F3: orm.NewJSON(map[string]int{"a": 8})}, {ID: uuid.NewV7(), F1: 32767, F3: orm.NewJSON(map[string]int{"a": 1})}, {ID: uuid.NewV7(), F0: new(int32(-4)), F1: 32767, F3: orm.NewJSON(map[string]int{"a": 6})}}), randStep([]Rand9V1{{ID: uuid.NewV7(), F0: new(int32(1)), F1: 32767, F3: orm.NewJSON(map[string]int{"a": 7}), F4: new(int32(-2)), F6: false}, {ID: uuid.NewV7(), F1: 0, F3: orm.NewJSON(map[string]int{"a": 7}), F5: new(orm.Date(orm.NewDate(1921, 2, 13))), F6: true, F7: new(float64(1.5))}, {ID: uuid.NewV7(), F0: new(int32(5)), F1: 32767, F2: new(int64(-9223372036854775808)), F3: orm.NewJSON(map[string]int{"a": 0}), F5: new(orm.Date(orm.NewDate(1919, 2, 21))), F6: false}}), randStep([]Rand9V2{{ID: uuid.NewV7(), F0: new(int32(1)), F1: -32768, F2: new(int64(5)), F3: orm.NewJSON(map[string]int{"a": 5}), F4: new(int32(-6)), F5: new(orm.Date(orm.NewDate(1993, 2, 12))), F6: false, F7: new(float64(1.5)), F8: 0, F9: "A", F10: 0}, {ID: uuid.NewV7(), F1: 0, F2: new(int64(-9223372036854775808)), F3: orm.NewJSON(map[string]int{"a": 5}), F5: new(orm.Date(orm.NewDate(2071, 2, 26))), F6: false, F7: new(float64(0)), F8: 1e+300, F9: "52", F10: 0}, {ID: uuid.NewV7(), F0: new(int32(5)), F1: 32767, F2: new(int64(0)), F3: orm.NewJSON(map[string]int{"a": 0}), F4: new(int32(-6)), F5: new(orm.Date(orm.NewDate(2074, 2, 7))), F6: true, F7: new(float64(1e+300)), F8: 0, F9: "\\", F10: 32767}}), randStep([]Rand9V3{{ID: uuid.NewV7(), F1: 32767, F2: new(int64(-9223372036854775808)), F3: orm.NewJSON(map[string]int{"a": 9}), F6: false, F7: new(float64(0)), F8: 1e+300, F9: "a", F10: 0, F11: new(uint32(4294967295)), F12: 9223372036854775807}, {ID: uuid.NewV7(), F0: new(int32(-4)), F1: 32767, F2: new(int64(-9223372036854775808)), F3: orm.NewJSON(map[string]int{"a": 1}), F5: new(orm.Date(orm.NewDate(1927, 2, 24))), F6: false, F7: new(float64(1.5)), F8: -2.25, F9: "ก ไก่", F10: 0, F12: 9223372036854775807}, {ID: uuid.NewV7(), F0: new(int32(-1)), F1: -32768, F3: orm.NewJSON(map[string]int{"a": 3}), F6: true, F7: new(float64(0)), F8: 0, F9: "A", F10: 0, F11: new(uint32(4294967295)), F12: 0}})},
	{randStep([]Rand10V0{{F1: new(int32(-8)), F2: 1}, {F0: new(int16(32767)), F1: new(int32(-8)), F2: 8}, {F0: new(int16(-32768)), F1: new(int32(2)), F2: -6}}), randStep([]Rand10V1{{F0: new(int16(32767)), F1: new(int32(-2)), F2: -5, F3: "ก", F4: new(uint32(4294967295)), F5: -2}, {F1: new(int32(-4)), F2: -4, F3: "ข ค", F5: -3}, {F2: 3, F3: "ข ค", F4: new(uint32(0)), F5: 2}}), randStep([]Rand10V2{{F0: new(int16(32767)), F1: new(int32(-7)), F2: -8, F3: "ข ค", F4: new(uint32(0)), F5: 6}, {F1: new(int32(8)), F2: 5, F3: "ก", F4: new(uint32(4294967295)), F5: -1}, {F2: 2, F3: "ข ค", F4: new(uint32(4294967295)), F5: -5, F6: new(int64(5))}}), randStep([]Rand10V3{{F0: new(int16(0)), F1: new(int32(-5)), F2: 6, F3: "ก", F5: 7, F6: new(int64(0)), F7: 1e+300, F9: new(uuid.UUID(uuid.NewV7())), F10: 1e+300}, {F0: new(int16(32767)), F2: 0, F3: "ข ค", F5: -8, F7: 0, F8: new(int16(0)), F10: -2.25}, {F0: new(int16(32767)), F1: new(int32(8)), F2: -8, F3: "ข ค", F4: new(uint32(4294967295)), F5: -4, F6: new(int64(5)), F7: 0, F8: new(int16(-32768)), F10: -2.25}})},
	{randStep([]Rand11V0{{F0: orm.NewDate(1958, 2, 26), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}, {F0: orm.NewDate(1934, 2, 28), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: orm.NewDate(2020, 2, 3)}}), randStep([]Rand11V1{{F0: orm.NewDate(1900, 2, 16), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F3: 0, F4: true}, {F0: orm.NewDate(2056, 2, 15), F1: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F4: true}, {F0: orm.NewDate(2086, 2, 4), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F3: 4294967295, F4: true}}), randStep([]Rand11V2{{F0: orm.NewDate(1920, 2, 3), F3: 4294967295, F4: true, F6: "A", F7: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 400119000, time.UTC))), F8: -2.25}, {F0: orm.NewDate(1998, 2, 2), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F3: 0, F4: true, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 7})), F6: "it's", F7: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 428731000, time.UTC))), F8: -2.25}, {F0: orm.NewDate(2079, 2, 7), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F3: 0, F4: true, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 3})), F6: "a", F8: 0}}), randStep([]Rand11V3{{F0: orm.NewDate(2080, 2, 13), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F3: 0, F4: true, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 5})), F6: "a ", F7: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 819606000, time.UTC))), F8: 1.5, F11: new(int32(1))}, {F0: orm.NewDate(1961, 2, 6), F1: new(uuid.UUID(uuid.NewV7())), F3: 0, F4: false, F6: "\\", F7: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 987856000, time.UTC))), F8: 0, F10: new(time.Time(time.Date(2026, 3, 4, 5, 6, 7, 21930000, time.UTC))), F11: new(int32(1))}, {F0: orm.NewDate(1951, 2, 1), F1: new(uuid.UUID(uuid.NewV7())), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F3: 4294967295, F4: true, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 1})), F6: "A", F7: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 573841000, time.UTC))), F8: 1e+300, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 7})), F11: new(int32(-3))}})},
	{randStep([]Rand12V0{{F0: orm.NewDate(2071, 2, 3)}, {F0: orm.NewDate(2011, 2, 19), F1: new(int32(1))}, {F0: orm.NewDate(1958, 2, 16), F1: new(int32(-3))}}), randStep([]Rand12V1{{F0: orm.NewDate(2068, 2, 18), F3: new(int32(-9))}, {F0: orm.NewDate(2027, 2, 11), F3: new(int32(6))}, {F0: orm.NewDate(1952, 2, 9), F1: new(int32(2)), F3: new(int32(-9))}}), randStep([]Rand12V2{{F0: orm.NewDate(1988, 2, 18), F1: new(int32(1)), F3: new(int32(-4)), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F5: 7, F6: new(orm.Date(orm.NewDate(2098, 2, 13))), F7: 5}, {F0: orm.NewDate(1951, 2, 1), F1: new(int32(2)), F3: new(int32(3)), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F5: -6, F6: new(orm.Date(orm.NewDate(1984, 2, 16))), F7: 0}, {F0: orm.NewDate(1925, 2, 11), F5: 1, F6: new(orm.Date(orm.NewDate(2088, 2, 13))), F7: 5}}), randStep([]Rand12V3{{F0: orm.NewDate(1986, 2, 3), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F5: -8, F6: new(orm.Date(orm.NewDate(2027, 2, 15))), F7: 0, F8: "x,y", F9: new(orm.Date(orm.NewDate(2012, 2, 23))), F10: 1.5}, {F0: orm.NewDate(2000, 2, 8), F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F5: 3, F6: new(orm.Date(orm.NewDate(1948, 2, 16))), F7: 0, F8: "x,y", F10: 1e+300}, {F0: orm.NewDate(2078, 2, 18), F3: new(int32(7)), F5: -9, F6: new(orm.Date(orm.NewDate(2055, 2, 24))), F7: 9223372036854775807, F8: "x,y", F10: 1e+300}})},
	{randStep([]Rand13V0{{Ka: "k0", Kb: 1, F0: 0, F1: orm.TimeOfDay{Hour: 21, Microsecond: 7}}, {Ka: "k0", Kb: 2, F0: 0, F1: orm.TimeOfDay{Hour: 12, Microsecond: 6}}, {Ka: "k0", Kb: 3, F0: 5, F1: orm.TimeOfDay{Hour: 6, Microsecond: 8}}}), randStep([]Rand13V1{{Ka: "k1", Kb: 1, F0: 0, F1: orm.TimeOfDay{Hour: 21, Microsecond: 7}, F3: 32767, F4: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 2, F0: -9223372036854775808, F1: orm.TimeOfDay{Hour: 5, Microsecond: 2}, F3: 32767}, {Ka: "k1", Kb: 3, F0: 0, F1: orm.TimeOfDay{Hour: 15, Microsecond: 2}, F2: new(float64(0)), F3: 0}}), randStep([]Rand13V2{{Ka: "k2", Kb: 1, F0: 9223372036854775807, F1: orm.TimeOfDay{Hour: 0, Microsecond: 9}, F2: new(float64(1e+300)), F3: -32768, F6: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 303382000, time.UTC)))}, {Ka: "k2", Kb: 2, F0: 0, F1: orm.TimeOfDay{Hour: 6, Microsecond: 2}, F3: -32768, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 617233000, time.UTC)))}, {Ka: "k2", Kb: 3, F0: 9223372036854775807, F1: orm.TimeOfDay{Hour: 13, Microsecond: 7}, F2: new(float64(1.5)), F3: 32767}}), randStep([]Rand13V3{{Ka: "k3", Kb: 1, F0: -9223372036854775808, F1: orm.TimeOfDay{Hour: 21, Microsecond: 1}, F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F7: 0, F8: 8, F9: 5, F10: false}, {Ka: "k3", Kb: 2, F0: 5, F1: orm.TimeOfDay{Hour: 4, Microsecond: 6}, F3: -32768, F6: new(time.Time(time.Date(1971, 3, 4, 5, 6, 7, 810748000, time.UTC))), F7: 1.5, F8: 5, F9: -9223372036854775808, F10: false}, {Ka: "k3", Kb: 3, F0: 0, F1: orm.TimeOfDay{Hour: 18, Microsecond: 8}, F2: new(float64(-2.25)), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F7: 1.5, F8: -8, F9: 0, F10: true}})},
	{randStep([]Rand14V0{{ID: uuid.NewV7(), F0: 1.5, F1: orm.NewJSON(map[string]int{"a": 7}), F3: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 930882000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 9}), F2: new(orm.Date(orm.NewDate(1995, 2, 12))), F4: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewJSON(map[string]int{"a": 6}), F2: new(orm.Date(orm.NewDate(2067, 2, 19))), F3: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 744229000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand14V1{{ID: uuid.NewV7(), F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 8}), F2: new(orm.Date(orm.NewDate(1969, 2, 14))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 7}))}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewJSON(map[string]int{"a": 5}), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 3}))}, {ID: uuid.NewV7(), F0: 1.5, F1: orm.NewJSON(map[string]int{"a": 5}), F2: new(orm.Date(orm.NewDate(2066, 2, 19))), F3: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 450422000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 2}))}}), randStep([]Rand14V2{{ID: uuid.NewV7(), F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 0}), F2: new(orm.Date(orm.NewDate(2042, 2, 21))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 1})), F6: new(string("a")), F7: true}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewJSON(map[string]int{"a": 0}), F2: new(orm.Date(orm.NewDate(1936, 2, 2))), F3: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 617231000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 1})), F7: true}, {ID: uuid.NewV7(), F0: -2.25, F1: orm.NewJSON(map[string]int{"a": 6}), F2: new(orm.Date(orm.NewDate(1932, 2, 10))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 1})), F6: new(string("")), F7: true, F8: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 351843000, time.UTC)))}}), randStep([]Rand14V3{{ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewJSON(map[string]int{"a": 7}), F2: new(orm.Date(orm.NewDate(2043, 2, 14))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 2})), F6: new(string("a ")), F7: true, F8: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 357054000, time.UTC))), F9: "it's", F10: new(float64(0)), F11: 4294967295}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewJSON(map[string]int{"a": 9}), F3: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 93401000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 1})), F6: new(string("a")), F7: true, F9: "x,y", F11: 0}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewJSON(map[string]int{"a": 9}), F3: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 741820000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 8})), F7: true, F9: "x,y", F11: 4294967295}})},
	{randStep([]Rand15V0{{F0: orm.NewDate(1948, 2, 19), F2: 0, F3: time.Date(2028, 3, 4, 5, 6, 7, 929580000, time.UTC)}, {F0: orm.NewDate(2043, 2, 12), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F2: 4294967295, F3: time.Date(1981, 3, 4, 5, 6, 7, 26057000, time.UTC)}, {F0: orm.NewDate(2011, 2, 6), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F2: 4294967295, F3: time.Date(2015, 3, 4, 5, 6, 7, 648611000, time.UTC)}}), randStep([]Rand15V1{{F0: orm.NewDate(2038, 2, 12), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F2: 0, F3: time.Date(1997, 3, 4, 5, 6, 7, 13058000, time.UTC), F4: new(string("it's")), F5: new(orm.Date(orm.NewDate(1928, 2, 12))), F6: "x,y", F7: new(string("x,y"))}, {F0: orm.NewDate(1929, 2, 20), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F2: 0, F3: time.Date(2036, 3, 4, 5, 6, 7, 758977000, time.UTC), F4: new(string("\\")), F6: "x,y"}, {F0: orm.NewDate(2090, 2, 21), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F2: 4294967295, F3: time.Date(2023, 3, 4, 5, 6, 7, 566800000, time.UTC), F5: new(orm.Date(orm.NewDate(1923, 2, 26))), F6: "it's", F7: new(string("it's"))}}), randStep([]Rand15V2{{F0: orm.NewDate(1978, 2, 7), F2: 0, F3: time.Date(1994, 3, 4, 5, 6, 7, 902845000, time.UTC), F5: new(orm.Date(orm.NewDate(1973, 2, 4))), F6: "x,y", F8: -9223372036854775808, F10: -9223372036854775808, F11: new(int64(9223372036854775807))}, {F0: orm.NewDate(1935, 2, 13), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F2: 4294967295, F3: time.Date(1986, 3, 4, 5, 6, 7, 231640000, time.UTC), F6: "x,y", F8: -9223372036854775808, F9: new(orm.Date(orm.NewDate(2098, 2, 18))), F10: 0}, {F0: orm.NewDate(1923, 2, 26), F2: 4294967295, F3: time.Date(2032, 3, 4, 5, 6, 7, 441284000, time.UTC), F4: new(string("")), F5: new(orm.Date(orm.NewDate(2058, 2, 19))), F6: "x,y", F7: new(string("x,y")), F8: 5, F9: new(orm.Date(orm.NewDate(2006, 2, 9))), F10: -9223372036854775808, F11: new(int64(5))}}), randStep([]Rand15V3{{F0: orm.NewDate(1906, 2, 17), F2: 0, F3: time.Date(2028, 3, 4, 5, 6, 7, 309004000, time.UTC), F6: "x,y", F7: new(string("x,y")), F8: -9223372036854775808, F9: new(orm.Date(orm.NewDate(2046, 2, 9))), F10: 0, F12: new(bool(true)), F13: 9223372036854775807}, {F0: orm.NewDate(1934, 2, 2), F2: 0, F3: time.Date(2010, 3, 4, 5, 6, 7, 249366000, time.UTC), F4: new(string("ก ไก่")), F5: new(orm.Date(orm.NewDate(1910, 2, 15))), F6: "it's", F7: new(string("it's")), F8: 9223372036854775807, F9: new(orm.Date(orm.NewDate(1947, 2, 13))), F10: 0, F11: new(int64(9223372036854775807)), F12: new(bool(true)), F13: 5}, {F0: orm.NewDate(1963, 2, 22), F2: 4294967295, F3: time.Date(2034, 3, 4, 5, 6, 7, 172117000, time.UTC), F6: "x,y", F7: new(string("x,y")), F8: 0, F9: new(orm.Date(orm.NewDate(2046, 2, 12))), F10: 5, F11: new(int64(5)), F13: 5}})},
}
