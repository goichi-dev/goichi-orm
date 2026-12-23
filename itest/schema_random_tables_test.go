package itest

import (
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

var _ = time.UTC
var _ uuid.UUID

type Rand0V0 struct {
	ID int64
	F0 orm.Date `orm:"user,index=ri0_0_idx:desc"`
	F1 string   `orm:"HOSP,size=50"`
}

func (Rand0V0) TableName() string { return "orm_rand_0" }

type Rand0V1 struct {
	ID int64
	F0 orm.Date                  `orm:"user,index=ri0_0_idx:desc,index=ri0_1_idx:desc"`
	F1 string                    `orm:"HOSP,size=50"`
	F2 *time.Time                `orm:"group,comment=50% x; -- y"`
	F3 bool                      `orm:"rank"`
	F4 *orm.JSON[map[string]int] `orm:"type_"`
}

func (Rand0V1) TableName() string { return "orm_rand_0" }

type Rand0V2 struct {
	ID int64
	F0 orm.Date                  `orm:"user,index=ri0_0_idx:desc,index=ri0_1_idx:desc"`
	F1 string                    `orm:"HOSP,size=50"`
	F2 *time.Time                `orm:"group,comment=50% x; -- y"`
	F3 bool                      `orm:"rank"`
	F4 *orm.JSON[map[string]int] `orm:"type_"`
	F5 *int32                    `orm:"row,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย"`
	F6 *time.Time                `orm:"สถานะ"`
	F7 *uuid.UUID                `orm:"Mixed"`
	F8 *int64                    `orm:"note"`
}

func (Rand0V2) TableName() string { return "orm_rand_0" }

type Rand0V3 struct {
	ID  int64
	F0  orm.Date                  `orm:"user,index=ri0_0_idx:desc,index=ri0_1_idx:desc"`
	F1  string                    `orm:"HOSP,size=50,index=ri0_3_idx"`
	F2  *time.Time                `orm:"group,comment=50% x; -- y"`
	F3  bool                      `orm:"rank"`
	F4  *orm.JSON[map[string]int] `orm:"type_"`
	F5  *int32                    `orm:"row,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย,index=ri0_3_idx:desc"`
	F6  *time.Time                `orm:"สถานะ"`
	F7  *uuid.UUID                `orm:"Mixed"`
	F8  *int64                    `orm:"note"`
	F9  int64                     `orm:"x"`
	F10 bool                      `orm:"default_,index=ri0_3_idx"`
	F11 int32                     `orm:"check,comment='a ? $1 @b'"`
}

func (Rand0V3) TableName() string { return "orm_rand_0" }

type Rand1V0 struct {
	ID uuid.UUID
	F0 int64  `orm:"group,comment='a ? $1 @b',index=ri1_0_idx"`
	F1 uint32 `orm:"from_date,index=ri1_0_idx"`
}

func (Rand1V0) TableName() string { return "orm_rand_1" }

type Rand1V1 struct {
	ID uuid.UUID
	F0 int64                     `orm:"group,comment='a ? $1 @b',index=ri1_0_idx"`
	F1 uint32                    `orm:"from_date,index=ri1_0_idx"`
	F2 int64                     `orm:"user"`
	F3 *orm.TimeOfDay            `orm:"order"`
	F4 int32                     `orm:"ชื่อ_ไทย"`
	F5 *orm.JSON[map[string]int] `orm:"x"`
}

func (Rand1V1) TableName() string { return "orm_rand_1" }

type Rand1V2 struct {
	ID uuid.UUID
	F0 int64                     `orm:"group,comment='a ? $1 @b',index=ri1_0_idx,index=ri1_2_idx:desc"`
	F1 uint32                    `orm:"from_date,index=ri1_0_idx"`
	F2 int64                     `orm:"user,index=ri1_2_idx"`
	F3 *orm.TimeOfDay            `orm:"order"`
	F4 int32                     `orm:"ชื่อ_ไทย"`
	F5 *orm.JSON[map[string]int] `orm:"x"`
	F6 bool                      `orm:"key,default=false,index=ri1_2_idx:desc"`
	F7 int32                     `orm:"name,comment='it''s, ok'"`
}

func (Rand1V2) TableName() string { return "orm_rand_1" }

type Rand1V3 struct {
	ID  uuid.UUID
	F0  int64                     `orm:"group,comment='a ? $1 @b',index=ri1_0_idx,index=ri1_2_idx:desc,index=ri1_3_idx:desc"`
	F1  uint32                    `orm:"from_date,index=ri1_0_idx"`
	F2  int64                     `orm:"user,index=ri1_2_idx"`
	F3  *orm.TimeOfDay            `orm:"order,index=ri1_3_idx"`
	F4  int32                     `orm:"ชื่อ_ไทย"`
	F5  *orm.JSON[map[string]int] `orm:"x"`
	F6  bool                      `orm:"key,default=false,index=ri1_2_idx:desc"`
	F7  int32                     `orm:"name,comment='it''s, ok'"`
	F8  *orm.Date                 `orm:"row"`
	F9  uint32                    `orm:"size_"`
	F10 float64                   `orm:"check,default=-0.25"`
}

func (Rand1V3) TableName() string { return "orm_rand_1" }

type Rand2V0 struct {
	ID int64
	F0 int32                    `orm:"from_date,comment=ชื่อ: ไทย,index=ri2_0_idx"`
	F1 *int64                   `orm:"Mixed,index=ri2_0_idx"`
	F2 orm.JSON[map[string]int] `orm:"note"`
	F3 int16                    `orm:"select,index=ri2_0_idx:desc"`
}

func (Rand2V0) TableName() string { return "orm_rand_Mixed2" }

type Rand2V1 struct {
	ID int64
	F0 int32                    `orm:"from_date,comment=ชื่อ: ไทย,index=ri2_0_idx"`
	F1 *int64                   `orm:"Mixed,index=ri2_0_idx"`
	F2 orm.JSON[map[string]int] `orm:"note"`
	F3 int16                    `orm:"select,index=ri2_0_idx:desc"`
	F4 int64                    `orm:"rank,comment='it''s, ok'"`
	F5 int32                    `orm:"x,oneof=1 2 -3,default=2"`
}

func (Rand2V1) TableName() string { return "orm_rand_Mixed2" }

type Rand2V2 struct {
	ID int64
	F0 int32                    `orm:"from_date,comment=ชื่อ: ไทย,index=ri2_0_idx"`
	F1 *int64                   `orm:"Mixed,index=ri2_0_idx"`
	F2 orm.JSON[map[string]int] `orm:"note"`
	F3 int16                    `orm:"select,index=ri2_0_idx:desc,index=ri2_2_idx"`
	F4 int64                    `orm:"rank,comment='it''s, ok'"`
	F5 int32                    `orm:"x,oneof=1 2 -3,default=2"`
	F6 *int32                   `orm:"count,oneof=1 2 -3,default=2"`
	F7 *uuid.UUID               `orm:"primary,comment='a ? $1 @b'"`
	F8 int16                    `db:"index" orm:"oneof=1 2 -3,default=2"`
	F9 *orm.TimeOfDay           `orm:"user"`
}

func (Rand2V2) TableName() string { return "orm_rand_Mixed2" }

type Rand2V3 struct {
	ID  int64
	F0  int32                    `orm:"from_date,comment=ชื่อ: ไทย,index=ri2_0_idx"`
	F1  *int64                   `orm:"Mixed,index=ri2_0_idx"`
	F2  orm.JSON[map[string]int] `orm:"note"`
	F3  int16                    `orm:"select,index=ri2_0_idx:desc,index=ri2_2_idx"`
	F4  int64                    `orm:"rank,comment='it''s, ok'"`
	F5  int32                    `orm:"x,oneof=1 2 -3,default=2"`
	F6  *int32                   `orm:"count,oneof=1 2 -3,default=2"`
	F7  *uuid.UUID               `orm:"primary,comment='a ? $1 @b',index=ri2_3_idx"`
	F8  int16                    `db:"index" orm:"oneof=1 2 -3,default=2"`
	F9  *orm.TimeOfDay           `orm:"user"`
	F10 *int64                   `orm:"default_"`
}

func (Rand2V3) TableName() string { return "orm_rand_Mixed2" }

type Rand3V0 struct {
	ID int64
	F0 *uuid.UUID `orm:"limit"`
	F1 *bool      `orm:"check,default=false,comment=50% x; -- y,index=ri3_0_idx:desc"`
}

func (Rand3V0) TableName() string { return "orm_rand_3" }

type Rand3V1 struct {
	ID int64
	F0 *uuid.UUID `orm:"limit,index=ri3_1_idx:desc"`
	F1 *bool      `orm:"check,default=false,comment=50% x; -- y,index=ri3_0_idx:desc,index=ri3_1_idx"`
	F2 string     `orm:"order,enum='a' 'b',default='a'"`
}

func (Rand3V1) TableName() string { return "orm_rand_3" }

type Rand3V2 struct {
	ID int64
	F0 *uuid.UUID                `orm:"limit,index=ri3_1_idx:desc,index=ri3_2_idx"`
	F1 *bool                     `orm:"check,default=false,comment=50% x; -- y,index=ri3_0_idx:desc,index=ri3_1_idx"`
	F2 string                    `orm:"order,enum='a' 'b',default='a'"`
	F3 uint32                    `orm:"row,index=ri3_2_idx:desc"`
	F4 *orm.JSON[map[string]int] `orm:"rank"`
	F5 int64                     `orm:"name,index=ri3_2_idx"`
}

func (Rand3V2) TableName() string { return "orm_rand_3" }

type Rand3V3 struct {
	ID int64
	F0 *uuid.UUID                `orm:"limit,index=ri3_1_idx:desc,index=ri3_2_idx"`
	F1 *bool                     `orm:"check,default=false,comment=50% x; -- y,index=ri3_0_idx:desc,index=ri3_1_idx"`
	F2 string                    `orm:"order,enum='a' 'b',default='a'"`
	F3 uint32                    `orm:"row,index=ri3_2_idx:desc"`
	F4 *orm.JSON[map[string]int] `orm:"rank"`
	F5 int64                     `orm:"name,index=ri3_2_idx"`
	F6 int32                     `orm:"a1,index=ri3_3_idx"`
	F7 *orm.Date                 `orm:"type_,index=ri3_3_idx:desc"`
	F8 int32                     `orm:"default_,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri3_3_idx"`
}

func (Rand3V3) TableName() string { return "orm_rand_3" }

type Rand4V0 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"select,comment='a ? $1 @b'"`
	F1 int16          `orm:"order,default=0,index=ri4_0_idx"`
	F2 *float64       `orm:"size_,comment='a ? $1 @b'"`
}

func (Rand4V0) TableName() string { return "orm_rand_Mixed4" }

type Rand4V1 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"select,comment='a ? $1 @b',index=ri4_1_idx"`
	F1 int16          `orm:"order,default=0,index=ri4_0_idx,index=ri4_1_idx:desc"`
	F2 *float64       `orm:"size_,comment='a ? $1 @b'"`
	F3 int16          `orm:"from_date,index=ri4_1_idx:desc"`
}

func (Rand4V1) TableName() string { return "orm_rand_Mixed4" }

type Rand4V2 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"select,comment='a ? $1 @b',index=ri4_1_idx"`
	F1 int16          `orm:"order,default=0,index=ri4_0_idx,index=ri4_1_idx:desc"`
	F2 *float64       `orm:"size_,comment='a ? $1 @b'"`
	F3 int16          `orm:"from_date,index=ri4_1_idx:desc"`
	F4 string         `orm:"check,size=20,default='it''s',comment=ชื่อ: ไทย"`
	F5 *orm.TimeOfDay `orm:"key"`
	F6 *orm.TimeOfDay `orm:"ชื่อ_ไทย"`
	F7 uint32         `orm:"สถานะ"`
}

func (Rand4V2) TableName() string { return "orm_rand_Mixed4" }

type Rand4V3 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"select,comment='a ? $1 @b',index=ri4_1_idx"`
	F1 int16          `orm:"order,default=0,index=ri4_0_idx,index=ri4_1_idx:desc"`
	F2 *float64       `orm:"size_,comment='a ? $1 @b'"`
	F3 int16          `orm:"from_date,index=ri4_1_idx:desc"`
	F4 string         `orm:"check,size=20,default='it''s',comment=ชื่อ: ไทย"`
	F5 *orm.TimeOfDay `orm:"key"`
	F6 *orm.TimeOfDay `orm:"ชื่อ_ไทย"`
	F7 uint32         `orm:"สถานะ,index=ri4_3_idx"`
	F8 *int32         `orm:"row,default=-5"`
	F9 int16          `orm:"note"`
}

func (Rand4V3) TableName() string { return "orm_rand_Mixed4" }

type Rand5V0 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"group"`
	F1 *orm.JSON[map[string]int] `orm:"default_,comment='it''s, ok'"`
	F2 time.Time                 `orm:"primary,comment=ชื่อ: ไทย,index=ri5_0_idx:desc"`
}

func (Rand5V0) TableName() string { return "orm_rand_5" }

type Rand5V1 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"group"`
	F1 *orm.JSON[map[string]int] `orm:"default_,comment='it''s, ok'"`
	F2 time.Time                 `orm:"primary,comment=ชื่อ: ไทย,index=ri5_0_idx:desc"`
	F3 *uint32                   `orm:"check,index=ri5_1_idx"`
}

func (Rand5V1) TableName() string { return "orm_rand_5" }

type Rand5V2 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"group"`
	F1 *orm.JSON[map[string]int] `orm:"default_,comment='it''s, ok'"`
	F2 time.Time                 `orm:"primary,comment=ชื่อ: ไทย,index=ri5_0_idx:desc,index=ri5_2_idx:desc"`
	F3 *uint32                   `orm:"check,index=ri5_1_idx"`
	F4 int16                     `orm:"rank,oneof=1 2 -3,default=2"`
	F5 *int32                    `orm:"type_,index=ri5_2_idx"`
	F6 int16                     `orm:"limit,default=0,comment='it''s, ok'"`
}

func (Rand5V2) TableName() string { return "orm_rand_5" }

type Rand5V3 struct {
	ID  int64
	F0  *orm.TimeOfDay            `orm:"group"`
	F1  *orm.JSON[map[string]int] `orm:"default_,comment='it''s, ok'"`
	F2  time.Time                 `orm:"primary,comment=ชื่อ: ไทย,index=ri5_0_idx:desc,index=ri5_2_idx:desc"`
	F3  *uint32                   `orm:"check,index=ri5_1_idx"`
	F4  int16                     `orm:"rank,oneof=1 2 -3,default=2"`
	F5  *int32                    `orm:"type_,index=ri5_2_idx"`
	F6  int16                     `orm:"limit,default=0,comment='it''s, ok',index=ri5_3_idx"`
	F7  *time.Time                `orm:"from_date,index=ri5_3_idx"`
	F8  bool                      `db:"index" orm:"default=true"`
	F9  *orm.Date                 `orm:"select"`
	F10 bool                      `orm:"desc,default=true"`
}

func (Rand5V3) TableName() string { return "orm_rand_5" }

type Rand6V0 struct {
	ID int64
	F0 int64      `orm:"name,index=ri6_0_idx"`
	F1 *uuid.UUID `orm:"key,index=ri6_0_idx:desc"`
	F2 float64    `orm:"order,default=-0.25"`
}

func (Rand6V0) TableName() string { return "orm_rand_6" }

type Rand6V1 struct {
	ID int64
	F0 int64      `orm:"name,index=ri6_0_idx"`
	F1 *uuid.UUID `orm:"key,index=ri6_0_idx:desc,index=ri6_1_idx"`
	F2 float64    `orm:"order,default=-0.25"`
	F3 int32      `orm:"default_,default=-5,comment='it''s, ok'"`
	F4 *orm.Date  `orm:"values,comment=50% x; -- y"`
	F5 *orm.Date  `db:"index" orm:"index=ri6_1_idx:desc"`
}

func (Rand6V1) TableName() string { return "orm_rand_6" }

type Rand6V2 struct {
	ID int64
	F0 int64                     `orm:"name,index=ri6_0_idx"`
	F1 *uuid.UUID                `orm:"key,index=ri6_0_idx:desc,index=ri6_1_idx,index=ri6_2_idx"`
	F2 float64                   `orm:"order,default=-0.25"`
	F3 int32                     `orm:"default_,default=-5,comment='it''s, ok',index=ri6_2_idx"`
	F4 *orm.Date                 `orm:"values,comment=50% x; -- y,index=ri6_2_idx:desc"`
	F5 *orm.Date                 `db:"index" orm:"index=ri6_1_idx:desc"`
	F6 *orm.JSON[map[string]int] `orm:"row"`
	F7 int64                     `orm:"group"`
	F8 *uint32                   `orm:"from_date"`
}

func (Rand6V2) TableName() string { return "orm_rand_6" }

type Rand6V3 struct {
	ID  int64
	F0  int64                     `orm:"name,index=ri6_0_idx,index=ri6_3_idx"`
	F1  *uuid.UUID                `orm:"key,index=ri6_0_idx:desc,index=ri6_1_idx,index=ri6_2_idx"`
	F2  float64                   `orm:"order,default=-0.25"`
	F3  int32                     `orm:"default_,default=-5,comment='it''s, ok',index=ri6_2_idx"`
	F4  *orm.Date                 `orm:"values,comment=50% x; -- y,index=ri6_2_idx:desc"`
	F5  *orm.Date                 `db:"index" orm:"index=ri6_1_idx:desc"`
	F6  *orm.JSON[map[string]int] `orm:"row"`
	F7  int64                     `orm:"group"`
	F8  *uint32                   `orm:"from_date,index=ri6_3_idx"`
	F9  *orm.JSON[map[string]int] `orm:"count"`
	F10 *string                   `orm:"Mixed,size=50,comment='a ? $1 @b'"`
}

func (Rand6V3) TableName() string { return "orm_rand_6" }

type Rand7V0 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 []byte   `orm:"type_"`
	F1 *int16   `orm:"key,oneof=1 2 -3,default=2,index=ri7_0_idx:desc"`
	F2 *float64 `orm:"order"`
}

func (Rand7V0) TableName() string { return "orm_rand_7" }

type Rand7V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 []byte     `orm:"type_"`
	F1 *int16     `orm:"key,oneof=1 2 -3,default=2,index=ri7_0_idx:desc"`
	F2 *float64   `orm:"order"`
	F3 int64      `orm:"values"`
	F4 *time.Time `orm:"select"`
}

func (Rand7V1) TableName() string { return "orm_rand_7" }

type Rand7V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 []byte     `orm:"type_"`
	F1 *int16     `orm:"key,oneof=1 2 -3,default=2,index=ri7_0_idx:desc"`
	F2 *float64   `orm:"order"`
	F3 int64      `orm:"values"`
	F4 *time.Time `orm:"select"`
	F5 int16      `orm:"count,oneof=1 2 -3,default=2,index=ri7_2_idx"`
	F6 *uint32    `orm:"Mixed"`
	F7 int64      `orm:"note,comment=ชื่อ: ไทย"`
	F8 *orm.Date  `orm:"desc"`
}

func (Rand7V2) TableName() string { return "orm_rand_7" }

type Rand7V3 struct {
	Ka  string     `orm:"pk,size=10"`
	Kb  int32      `orm:"pk"`
	F0  []byte     `orm:"type_"`
	F1  *int16     `orm:"key,oneof=1 2 -3,default=2,index=ri7_0_idx:desc"`
	F2  *float64   `orm:"order"`
	F3  int64      `orm:"values"`
	F4  *time.Time `orm:"select"`
	F5  int16      `orm:"count,oneof=1 2 -3,default=2,index=ri7_2_idx,index=ri7_3_idx"`
	F6  *uint32    `orm:"Mixed"`
	F7  int64      `orm:"note,comment=ชื่อ: ไทย"`
	F8  *orm.Date  `orm:"desc"`
	F9  *uuid.UUID `orm:"limit"`
	F10 float64    `orm:"a1,default=1.5"`
}

func (Rand7V3) TableName() string { return "orm_rand_7" }

type Rand8V0 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,unique=ri8_0_idx"`
	F1 *uuid.UUID `orm:"default_,comment=ชื่อ: ไทย,unique=ri8_0_idx"`
	F2 uint32     `orm:"note"`
}

func (Rand8V0) TableName() string { return "orm_rand_8" }

type Rand8V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,unique=ri8_0_idx"`
	F1 *uuid.UUID `orm:"default_,comment=ชื่อ: ไทย,unique=ri8_0_idx"`
	F2 uint32     `orm:"note"`
	F3 float64    `orm:"primary,comment=50% x; -- y"`
	F4 string     `orm:"user,enum='a' 'b',default='a'"`
	F5 *uuid.UUID `orm:"Mixed,index=ri8_1_idx"`
}

func (Rand8V1) TableName() string { return "orm_rand_8" }

type Rand8V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,unique=ri8_0_idx,index=ri8_2_idx"`
	F1 *uuid.UUID `orm:"default_,comment=ชื่อ: ไทย,unique=ri8_0_idx,index=ri8_2_idx"`
	F2 uint32     `orm:"note"`
	F3 float64    `orm:"primary,comment=50% x; -- y"`
	F4 string     `orm:"user,enum='a' 'b',default='a'"`
	F5 *uuid.UUID `orm:"Mixed,index=ri8_1_idx"`
	F6 uint32     `orm:"limit"`
	F7 *int64     `orm:"สถานะ,index=ri8_2_idx:desc"`
}

func (Rand8V2) TableName() string { return "orm_rand_8" }

type Rand8V3 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,unique=ri8_0_idx,index=ri8_2_idx,index=ri8_3_idx"`
	F1 *uuid.UUID `orm:"default_,comment=ชื่อ: ไทย,unique=ri8_0_idx,index=ri8_2_idx"`
	F2 uint32     `orm:"note"`
	F3 float64    `orm:"primary,comment=50% x; -- y"`
	F4 string     `orm:"user,enum='a' 'b',default='a'"`
	F5 *uuid.UUID `orm:"Mixed,index=ri8_1_idx"`
	F6 uint32     `orm:"limit,index=ri8_3_idx"`
	F7 *int64     `orm:"สถานะ,index=ri8_2_idx:desc"`
	F8 int32      `db:"index"`
}

func (Rand8V3) TableName() string { return "orm_rand_8" }

type Rand9V0 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"user,comment=ชื่อ: ไทย"`
	F1 *orm.Date                 `orm:"group,index=ri9_0_idx"`
	F2 *float64                  `orm:"note,default=-0.25,comment='it''s, ok'"`
}

func (Rand9V0) TableName() string { return "orm_rand order9" }

type Rand9V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"user,comment=ชื่อ: ไทย"`
	F1 *orm.Date                 `orm:"group,index=ri9_0_idx,index=ri9_1_idx"`
	F2 *float64                  `orm:"note,default=-0.25,comment='it''s, ok'"`
	F3 int32                     `db:"index" orm:"comment='a ? $1 @b',index=ri9_1_idx"`
	F4 *uuid.UUID                `orm:"key,index=ri9_1_idx"`
	F5 float64                   `orm:"size_"`
}

func (Rand9V1) TableName() string { return "orm_rand order9" }

type Rand9V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"user,comment=ชื่อ: ไทย"`
	F1 *orm.Date                 `orm:"group,index=ri9_0_idx,index=ri9_1_idx"`
	F2 *float64                  `orm:"note,default=-0.25,comment='it''s, ok'"`
	F3 int32                     `db:"index" orm:"comment='a ? $1 @b',index=ri9_1_idx,index=ri9_2_idx"`
	F4 *uuid.UUID                `orm:"key,index=ri9_1_idx,index=ri9_2_idx:desc"`
	F5 float64                   `orm:"size_"`
	F6 uint32                    `orm:"from_date,comment='it''s, ok'"`
}

func (Rand9V2) TableName() string { return "orm_rand order9" }

type Rand9V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"user,comment=ชื่อ: ไทย"`
	F1 *orm.Date                 `orm:"group,index=ri9_0_idx,index=ri9_1_idx"`
	F2 *float64                  `orm:"note,default=-0.25,comment='it''s, ok'"`
	F3 int32                     `db:"index" orm:"comment='a ? $1 @b',index=ri9_1_idx,index=ri9_2_idx"`
	F4 *uuid.UUID                `orm:"key,index=ri9_1_idx,index=ri9_2_idx:desc"`
	F5 float64                   `orm:"size_"`
	F6 uint32                    `orm:"from_date,comment='it''s, ok'"`
	F7 int16                     `orm:"default_,default=7"`
}

func (Rand9V3) TableName() string { return "orm_rand order9" }

type Rand10V0 struct {
	ID uuid.UUID
	F0 time.Time `orm:"default_,index=ri10_0_idx"`
	F1 uint32    `orm:"rank,comment='a ? $1 @b',index=ri10_0_idx"`
	F2 int64     `orm:"สถานะ,index=ri10_0_idx"`
}

func (Rand10V0) TableName() string { return "orm_rand_10" }

type Rand10V1 struct {
	ID uuid.UUID
	F0 time.Time `orm:"default_,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F1 uint32    `orm:"rank,comment='a ? $1 @b',index=ri10_0_idx"`
	F2 int64     `orm:"สถานะ,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F3 int16     `orm:"name"`
	F4 *orm.Date `orm:"select,index=ri10_1_idx:desc"`
	F5 *int64    `orm:"x"`
}

func (Rand10V1) TableName() string { return "orm_rand_10" }

type Rand10V2 struct {
	ID uuid.UUID
	F0 time.Time  `orm:"default_,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F1 uint32     `orm:"rank,comment='a ? $1 @b',index=ri10_0_idx"`
	F2 int64      `orm:"สถานะ,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F3 int16      `orm:"name"`
	F4 *orm.Date  `orm:"select,index=ri10_1_idx:desc,index=ri10_2_idx"`
	F5 *int64     `orm:"x"`
	F6 *uuid.UUID `orm:"user"`
	F7 bool       `orm:"check,default=false"`
	F8 *string    `orm:"limit,size=50"`
}

func (Rand10V2) TableName() string { return "orm_rand_10" }

type Rand10V3 struct {
	ID uuid.UUID
	F0 time.Time  `orm:"default_,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F1 uint32     `orm:"rank,comment='a ? $1 @b',index=ri10_0_idx"`
	F2 int64      `orm:"สถานะ,index=ri10_0_idx,index=ri10_1_idx:desc"`
	F3 int16      `orm:"name"`
	F4 *orm.Date  `orm:"select,index=ri10_1_idx:desc,index=ri10_2_idx,index=ri10_3_idx"`
	F5 *int64     `orm:"x"`
	F6 *uuid.UUID `orm:"user"`
	F7 bool       `orm:"check,default=false"`
	F8 *string    `orm:"limit,size=50"`
	F9 *bool      `orm:"size_,default=true"`
}

func (Rand10V3) TableName() string { return "orm_rand_10" }

type Rand11V0 struct {
	ID int64
	F0 string     `orm:"rank,size=20,default='ไทย'"`
	F1 bool       `orm:"key,default=true"`
	F2 *uuid.UUID `orm:"สถานะ,index=ri11_0_idx:desc"`
	F3 int64      `orm:"group"`
}

func (Rand11V0) TableName() string { return "orm_rand_11" }

type Rand11V1 struct {
	ID int64
	F0 string                    `orm:"rank,size=20,default='ไทย',index=ri11_1_idx"`
	F1 bool                      `orm:"key,default=true"`
	F2 *uuid.UUID                `orm:"สถานะ,index=ri11_0_idx:desc"`
	F3 int64                     `orm:"group"`
	F4 float64                   `orm:"Mixed"`
	F5 *int16                    `orm:"from_date,default=-5,index=ri11_1_idx:desc"`
	F6 bool                      `orm:"ชื่อ_ไทย,index=ri11_1_idx"`
	F7 *orm.JSON[map[string]int] `orm:"row,comment=50% x; -- y"`
}

func (Rand11V1) TableName() string { return "orm_rand_11" }

type Rand11V2 struct {
	ID  int64
	F0  string                    `orm:"rank,size=20,default='ไทย',index=ri11_1_idx"`
	F1  bool                      `orm:"key,default=true"`
	F2  *uuid.UUID                `orm:"สถานะ,index=ri11_0_idx:desc"`
	F3  int64                     `orm:"group,index=ri11_2_idx"`
	F4  float64                   `orm:"Mixed"`
	F5  *int16                    `orm:"from_date,default=-5,index=ri11_1_idx:desc"`
	F6  bool                      `orm:"ชื่อ_ไทย,index=ri11_1_idx"`
	F7  *orm.JSON[map[string]int] `orm:"row,comment=50% x; -- y"`
	F8  float64                   `orm:"HOSP,default=-0.25"`
	F9  *orm.JSON[map[string]int] `orm:"values"`
	F10 float64                   `orm:"note"`
	F11 int16                     `orm:"count,oneof=1 2 -3,default=2"`
}

func (Rand11V2) TableName() string { return "orm_rand_11" }

type Rand11V3 struct {
	ID  int64
	F0  string                    `orm:"rank,size=20,default='ไทย',index=ri11_1_idx"`
	F1  bool                      `orm:"key,default=true"`
	F2  *uuid.UUID                `orm:"สถานะ,index=ri11_0_idx:desc,index=ri11_3_idx"`
	F3  int64                     `orm:"group,index=ri11_2_idx"`
	F4  float64                   `orm:"Mixed"`
	F5  *int16                    `orm:"from_date,default=-5,index=ri11_1_idx:desc,index=ri11_3_idx"`
	F6  bool                      `orm:"ชื่อ_ไทย,index=ri11_1_idx"`
	F7  *orm.JSON[map[string]int] `orm:"row,comment=50% x; -- y"`
	F8  float64                   `orm:"HOSP,default=-0.25"`
	F9  *orm.JSON[map[string]int] `orm:"values"`
	F10 float64                   `orm:"note"`
	F11 int16                     `orm:"count,oneof=1 2 -3,default=2"`
	F12 *string                   `orm:"order,size=50,comment='a ? $1 @b'"`
	F13 int32                     `orm:"select,comment='it''s, ok',index=ri11_3_idx"`
}

func (Rand11V3) TableName() string { return "orm_rand_11" }

type Rand12V0 struct {
	ID int64
	F0 *int16 `orm:"group,index=ri12_0_idx"`
	F1 string `orm:"key,size=20,index=ri12_0_idx:desc"`
}

func (Rand12V0) TableName() string { return "orm_rand_Mixed12" }

type Rand12V1 struct {
	ID int64
	F0 *int16  `orm:"group,index=ri12_0_idx,index=ri12_1_idx"`
	F1 string  `orm:"key,size=20,index=ri12_0_idx:desc,index=ri12_1_idx"`
	F2 string  `orm:"check,size=100"`
	F3 float64 `orm:"limit,default=-0.25,comment=ชื่อ: ไทย"`
	F4 *int64  `orm:"type_"`
}

func (Rand12V1) TableName() string { return "orm_rand_Mixed12" }

type Rand12V2 struct {
	ID int64
	F0 *int16     `orm:"group,index=ri12_0_idx,index=ri12_1_idx"`
	F1 string     `orm:"key,size=20,index=ri12_0_idx:desc,index=ri12_1_idx"`
	F2 string     `orm:"check,size=100"`
	F3 float64    `orm:"limit,default=-0.25,comment=ชื่อ: ไทย"`
	F4 *int64     `orm:"type_"`
	F5 *uuid.UUID `orm:"order,index=ri12_2_idx:desc"`
	F6 bool       `orm:"primary"`
	F7 *int64     `orm:"row,index=ri12_2_idx"`
}

func (Rand12V2) TableName() string { return "orm_rand_Mixed12" }

type Rand12V3 struct {
	ID int64
	F0 *int16         `orm:"group,index=ri12_0_idx,index=ri12_1_idx"`
	F1 string         `orm:"key,size=20,index=ri12_0_idx:desc,index=ri12_1_idx"`
	F2 string         `orm:"check,size=100"`
	F3 float64        `orm:"limit,default=-0.25,comment=ชื่อ: ไทย"`
	F4 *int64         `orm:"type_"`
	F5 *uuid.UUID     `orm:"order,index=ri12_2_idx:desc"`
	F6 bool           `orm:"primary"`
	F7 *int64         `orm:"row,index=ri12_2_idx"`
	F8 *orm.TimeOfDay `orm:"name"`
	F9 *orm.Date      `orm:"user"`
}

func (Rand12V3) TableName() string { return "orm_rand_Mixed12" }

type Rand13V0 struct {
	ID uuid.UUID
	F0 orm.Date   `orm:"primary,index=ri13_0_idx"`
	F1 *time.Time `orm:"from_date"`
	F2 *uuid.UUID `orm:"check"`
	F3 uint32     `orm:"user"`
	F4 *float64   `orm:"count,comment=50% x; -- y"`
}

func (Rand13V0) TableName() string { return "orm_rand_Mixed13" }

type Rand13V1 struct {
	ID uuid.UUID
	F0 orm.Date   `orm:"primary,index=ri13_0_idx"`
	F1 *time.Time `orm:"from_date"`
	F2 *uuid.UUID `orm:"check"`
	F3 uint32     `orm:"user"`
	F4 *float64   `orm:"count,comment=50% x; -- y"`
	F5 int64      `orm:"สถานะ,index=ri13_1_idx"`
}

func (Rand13V1) TableName() string { return "orm_rand_Mixed13" }

type Rand13V2 struct {
	ID uuid.UUID
	F0 orm.Date                  `orm:"primary,index=ri13_0_idx,index=ri13_2_idx"`
	F1 *time.Time                `orm:"from_date"`
	F2 *uuid.UUID                `orm:"check"`
	F3 uint32                    `orm:"user,index=ri13_2_idx"`
	F4 *float64                  `orm:"count,comment=50% x; -- y"`
	F5 int64                     `orm:"สถานะ,index=ri13_1_idx"`
	F6 *int16                    `db:"index" orm:"oneof=1 2 -3,default=2"`
	F7 *orm.JSON[map[string]int] `orm:"size_,comment='it''s, ok'"`
}

func (Rand13V2) TableName() string { return "orm_rand_Mixed13" }

type Rand13V3 struct {
	ID  uuid.UUID
	F0  orm.Date                  `orm:"primary,index=ri13_0_idx,index=ri13_2_idx"`
	F1  *time.Time                `orm:"from_date"`
	F2  *uuid.UUID                `orm:"check"`
	F3  uint32                    `orm:"user,index=ri13_2_idx"`
	F4  *float64                  `orm:"count,comment=50% x; -- y"`
	F5  int64                     `orm:"สถานะ,index=ri13_1_idx,index=ri13_3_idx"`
	F6  *int16                    `db:"index" orm:"oneof=1 2 -3,default=2"`
	F7  *orm.JSON[map[string]int] `orm:"size_,comment='it''s, ok'"`
	F8  *int16                    `orm:"limit"`
	F9  *time.Time                `orm:"type_"`
	F10 *uint32                   `orm:"values,index=ri13_3_idx"`
	F11 int64                     `orm:"name"`
}

func (Rand13V3) TableName() string { return "orm_rand_Mixed13" }

type Rand14V0 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 *float64 `orm:"size_,default=-0.25"`
	F1 *int64   `orm:"values,index=ri14_0_idx"`
}

func (Rand14V0) TableName() string { return "orm_rand_14" }

type Rand14V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *float64   `orm:"size_,default=-0.25"`
	F1 *int64     `orm:"values,index=ri14_0_idx,index=ri14_1_idx"`
	F2 *uuid.UUID `orm:"primary,index=ri14_1_idx"`
	F3 *uuid.UUID `orm:"HOSP"`
	F4 int64      `orm:"Mixed"`
	F5 *uuid.UUID `orm:"select"`
}

func (Rand14V1) TableName() string { return "orm_rand_14" }

type Rand14V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *float64   `orm:"size_,default=-0.25"`
	F1 *int64     `orm:"values,index=ri14_0_idx,index=ri14_1_idx"`
	F2 *uuid.UUID `orm:"primary,index=ri14_1_idx,index=ri14_2_idx"`
	F3 *uuid.UUID `orm:"HOSP,index=ri14_2_idx"`
	F4 int64      `orm:"Mixed"`
	F5 *uuid.UUID `orm:"select"`
	F6 *uint32    `orm:"check"`
	F7 bool       `orm:"row,comment=50% x; -- y"`
	F8 *string    `orm:"key,size=100,default=''"`
	F9 *uuid.UUID `orm:"default_"`
}

func (Rand14V2) TableName() string { return "orm_rand_14" }

type Rand14V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  *float64                  `orm:"size_,default=-0.25"`
	F1  *int64                    `orm:"values,index=ri14_0_idx,index=ri14_1_idx"`
	F2  *uuid.UUID                `orm:"primary,index=ri14_1_idx,index=ri14_2_idx"`
	F3  *uuid.UUID                `orm:"HOSP,index=ri14_2_idx"`
	F4  int64                     `orm:"Mixed"`
	F5  *uuid.UUID                `orm:"select"`
	F6  *uint32                   `orm:"check"`
	F7  bool                      `orm:"row,comment=50% x; -- y"`
	F8  *string                   `orm:"key,size=100,default=''"`
	F9  *uuid.UUID                `orm:"default_"`
	F10 float64                   `orm:"order"`
	F11 *orm.JSON[map[string]int] `orm:"desc"`
	F12 uint32                    `orm:"type_,index=ri14_3_idx:desc"`
}

func (Rand14V3) TableName() string { return "orm_rand_14" }

type Rand15V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 time.Time `orm:"rank,index=ri15_0_idx"`
	F1 []byte    `orm:"primary"`
	F2 *uint32   `orm:"ชื่อ_ไทย,index=ri15_0_idx"`
	F3 string    `orm:"HOSP,size=20,index=ri15_0_idx"`
}

func (Rand15V0) TableName() string { return "orm_rand_15" }

type Rand15V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 time.Time  `orm:"rank,index=ri15_0_idx,index=ri15_1_idx"`
	F1 []byte     `orm:"primary"`
	F2 *uint32    `orm:"ชื่อ_ไทย,index=ri15_0_idx"`
	F3 string     `orm:"HOSP,size=20,index=ri15_0_idx,index=ri15_1_idx:desc"`
	F4 *time.Time `orm:"check,index=ri15_1_idx"`
}

func (Rand15V1) TableName() string { return "orm_rand_15" }

type Rand15V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 time.Time  `orm:"rank,index=ri15_0_idx,index=ri15_1_idx,index=ri15_2_idx"`
	F1 []byte     `orm:"primary"`
	F2 *uint32    `orm:"ชื่อ_ไทย,index=ri15_0_idx,index=ri15_2_idx"`
	F3 string     `orm:"HOSP,size=20,index=ri15_0_idx,index=ri15_1_idx:desc,index=ri15_2_idx:desc"`
	F4 *time.Time `orm:"check,index=ri15_1_idx"`
	F5 *uuid.UUID `orm:"name,comment='a ? $1 @b'"`
	F6 *uuid.UUID `orm:"from_date"`
}

func (Rand15V2) TableName() string { return "orm_rand_15" }

type Rand15V3 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 time.Time      `orm:"rank,index=ri15_0_idx,index=ri15_1_idx,index=ri15_2_idx"`
	F1 []byte         `orm:"primary"`
	F2 *uint32        `orm:"ชื่อ_ไทย,index=ri15_0_idx,index=ri15_2_idx,index=ri15_3_idx"`
	F3 string         `orm:"HOSP,size=20,index=ri15_0_idx,index=ri15_1_idx:desc,index=ri15_2_idx:desc"`
	F4 *time.Time     `orm:"check,index=ri15_1_idx,index=ri15_3_idx:desc"`
	F5 *uuid.UUID     `orm:"name,comment='a ? $1 @b'"`
	F6 *uuid.UUID     `orm:"from_date"`
	F7 *string        `orm:"Mixed,size=50"`
	F8 float64        `orm:"x"`
	F9 *orm.TimeOfDay `orm:"row,index=ri15_3_idx"`
}

func (Rand15V3) TableName() string { return "orm_rand_15" }

type Rand16V0 struct {
	ID uuid.UUID
	F0 *orm.Date                 `orm:"count"`
	F1 int32                     `orm:"limit"`
	F2 *orm.JSON[map[string]int] `orm:"check"`
	F3 *uint32                   `orm:"primary,index=ri16_0_idx"`
}

func (Rand16V0) TableName() string { return "orm_rand_ตาราง16" }

type Rand16V1 struct {
	ID uuid.UUID
	F0 *orm.Date                 `orm:"count"`
	F1 int32                     `orm:"limit"`
	F2 *orm.JSON[map[string]int] `orm:"check"`
	F3 *uint32                   `orm:"primary,index=ri16_0_idx"`
	F4 *orm.TimeOfDay            `orm:"rank"`
	F5 *uuid.UUID                `db:"index"`
	F6 *uint32                   `orm:"Mixed"`
	F7 *bool                     `orm:"size_"`
}

func (Rand16V1) TableName() string { return "orm_rand_ตาราง16" }

type Rand16V2 struct {
	ID uuid.UUID
	F0 *orm.Date                 `orm:"count,index=ri16_2_idx:desc"`
	F1 int32                     `orm:"limit"`
	F2 *orm.JSON[map[string]int] `orm:"check"`
	F3 *uint32                   `orm:"primary,index=ri16_0_idx"`
	F4 *orm.TimeOfDay            `orm:"rank"`
	F5 *uuid.UUID                `db:"index"`
	F6 *uint32                   `orm:"Mixed,index=ri16_2_idx"`
	F7 *bool                     `orm:"size_"`
	F8 *orm.TimeOfDay            `orm:"ชื่อ_ไทย"`
	F9 bool                      `orm:"group,default=true,index=ri16_2_idx:desc"`
}

func (Rand16V2) TableName() string { return "orm_rand_ตาราง16" }

type Rand16V3 struct {
	ID  uuid.UUID
	F0  *orm.Date                 `orm:"count,index=ri16_2_idx:desc"`
	F1  int32                     `orm:"limit"`
	F2  *orm.JSON[map[string]int] `orm:"check"`
	F3  *uint32                   `orm:"primary,index=ri16_0_idx"`
	F4  *orm.TimeOfDay            `orm:"rank"`
	F5  *uuid.UUID                `db:"index"`
	F6  *uint32                   `orm:"Mixed,index=ri16_2_idx"`
	F7  *bool                     `orm:"size_"`
	F8  *orm.TimeOfDay            `orm:"ชื่อ_ไทย"`
	F9  bool                      `orm:"group,default=true,index=ri16_2_idx:desc"`
	F10 bool                      `orm:"from_date,index=ri16_3_idx:desc"`
	F11 *uuid.UUID                `orm:"type_"`
	F12 *int16                    `orm:"order,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย"`
}

func (Rand16V3) TableName() string { return "orm_rand_ตาราง16" }

type Rand17V0 struct {
	ID int64
	F0 int64  `orm:"limit,index=ri17_0_idx"`
	F1 *int32 `orm:"row,index=ri17_0_idx"`
	F2 []byte `orm:"ชื่อ_ไทย"`
}

func (Rand17V0) TableName() string { return "orm_rand_ตาราง17" }

type Rand17V1 struct {
	ID int64
	F0 int64                     `orm:"limit,index=ri17_0_idx"`
	F1 *int32                    `orm:"row,index=ri17_0_idx"`
	F2 []byte                    `orm:"ชื่อ_ไทย"`
	F3 *bool                     `orm:"count,default=true"`
	F4 uint32                    `orm:"type_"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
}

func (Rand17V1) TableName() string { return "orm_rand_ตาราง17" }

type Rand17V2 struct {
	ID int64
	F0 int64                     `orm:"limit,index=ri17_0_idx"`
	F1 *int32                    `orm:"row,index=ri17_0_idx,index=ri17_2_idx:desc"`
	F2 []byte                    `orm:"ชื่อ_ไทย"`
	F3 *bool                     `orm:"count,default=true"`
	F4 uint32                    `orm:"type_"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
	F6 *orm.TimeOfDay            `orm:"rank"`
	F7 *orm.Date                 `orm:"สถานะ"`
	F8 int32                     `orm:"HOSP"`
	F9 *orm.TimeOfDay            `orm:"default_"`
}

func (Rand17V2) TableName() string { return "orm_rand_ตาราง17" }

type Rand17V3 struct {
	ID  int64
	F0  int64                     `orm:"limit,index=ri17_0_idx"`
	F1  *int32                    `orm:"row,index=ri17_0_idx,index=ri17_2_idx:desc"`
	F2  []byte                    `orm:"ชื่อ_ไทย"`
	F3  *bool                     `orm:"count,default=true"`
	F4  uint32                    `orm:"type_"`
	F5  *orm.JSON[map[string]int] `orm:"primary"`
	F6  *orm.TimeOfDay            `orm:"rank"`
	F7  *orm.Date                 `orm:"สถานะ"`
	F8  int32                     `orm:"HOSP"`
	F9  *orm.TimeOfDay            `orm:"default_"`
	F10 *orm.Date                 `orm:"x"`
	F11 *string                   `orm:"select,size=100,default='a b',comment=ชื่อ: ไทย"`
	F12 *orm.TimeOfDay            `orm:"key,index=ri17_3_idx:desc"`
}

func (Rand17V3) TableName() string { return "orm_rand_ตาราง17" }

type Rand18V0 struct {
	ID int64
	F0 *time.Time    `orm:"name"`
	F1 orm.TimeOfDay `orm:"size_"`
}

func (Rand18V0) TableName() string { return "orm_rand_18" }

type Rand18V1 struct {
	ID int64
	F0 *time.Time    `orm:"name"`
	F1 orm.TimeOfDay `orm:"size_"`
	F2 int16         `orm:"primary,index=ri18_1_idx"`
	F3 *time.Time    `orm:"สถานะ,comment='it''s, ok'"`
	F4 uint32        `orm:"default_"`
	F5 bool          `orm:"x"`
}

func (Rand18V1) TableName() string { return "orm_rand_18" }

type Rand18V2 struct {
	ID int64
	F0 *time.Time                `orm:"name"`
	F1 orm.TimeOfDay             `orm:"size_"`
	F2 int16                     `orm:"primary,index=ri18_1_idx"`
	F3 *time.Time                `orm:"สถานะ,comment='it''s, ok'"`
	F4 uint32                    `orm:"default_"`
	F5 bool                      `orm:"x"`
	F6 *int16                    `db:"index"`
	F7 *orm.JSON[map[string]int] `orm:"ชื่อ_ไทย"`
	F8 *uuid.UUID                `orm:"from_date"`
	F9 *orm.TimeOfDay            `orm:"limit"`
}

func (Rand18V2) TableName() string { return "orm_rand_18" }

type Rand18V3 struct {
	ID  int64
	F0  *time.Time                `orm:"name"`
	F1  orm.TimeOfDay             `orm:"size_"`
	F2  int16                     `orm:"primary,index=ri18_1_idx"`
	F3  *time.Time                `orm:"สถานะ,comment='it''s, ok',index=ri18_3_idx"`
	F4  uint32                    `orm:"default_"`
	F5  bool                      `orm:"x"`
	F6  *int16                    `db:"index"`
	F7  *orm.JSON[map[string]int] `orm:"ชื่อ_ไทย"`
	F8  *uuid.UUID                `orm:"from_date"`
	F9  *orm.TimeOfDay            `orm:"limit"`
	F10 *orm.Date                 `orm:"a1"`
	F11 string                    `orm:"select,size=100,oneof='a' 'b',default='a'"`
	F12 *uuid.UUID                `orm:"type_"`
	F13 *uuid.UUID                `orm:"key"`
}

func (Rand18V3) TableName() string { return "orm_rand_18" }

type Rand19V0 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"values,comment='it''s, ok'"`
	F1 float64        `orm:"name,default=1.5"`
	F2 orm.TimeOfDay  `db:"index" orm:"comment='a ? $1 @b'"`
	F3 time.Time      `orm:"default_,index=ri19_0_idx:desc"`
}

func (Rand19V0) TableName() string { return "orm_rand order19" }

type Rand19V1 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"values,comment='it''s, ok'"`
	F1 float64        `orm:"name,default=1.5"`
	F2 orm.TimeOfDay  `db:"index" orm:"comment='a ? $1 @b',index=ri19_1_idx"`
	F3 time.Time      `orm:"default_,index=ri19_0_idx:desc,index=ri19_1_idx"`
	F4 int16          `orm:"ชื่อ_ไทย,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F5 float64        `orm:"primary,default=1.5"`
	F6 *uint32        `orm:"rank,comment=50% x; -- y,index=ri19_1_idx"`
}

func (Rand19V1) TableName() string { return "orm_rand order19" }

type Rand19V2 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"values,comment='it''s, ok'"`
	F1 float64                   `orm:"name,default=1.5"`
	F2 orm.TimeOfDay             `db:"index" orm:"comment='a ? $1 @b',index=ri19_1_idx,index=ri19_2_idx"`
	F3 time.Time                 `orm:"default_,index=ri19_0_idx:desc,index=ri19_1_idx,index=ri19_2_idx:desc"`
	F4 int16                     `orm:"ชื่อ_ไทย,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F5 float64                   `orm:"primary,default=1.5"`
	F6 *uint32                   `orm:"rank,comment=50% x; -- y,index=ri19_1_idx,index=ri19_2_idx"`
	F7 *orm.JSON[map[string]int] `orm:"user"`
	F8 *float64                  `orm:"row,comment='it''s, ok'"`
}

func (Rand19V2) TableName() string { return "orm_rand order19" }

type Rand19V3 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"values,comment='it''s, ok'"`
	F1 float64                   `orm:"name,default=1.5"`
	F2 orm.TimeOfDay             `db:"index" orm:"comment='a ? $1 @b',index=ri19_1_idx,index=ri19_2_idx"`
	F3 time.Time                 `orm:"default_,index=ri19_0_idx:desc,index=ri19_1_idx,index=ri19_2_idx:desc,index=ri19_3_idx:desc"`
	F4 int16                     `orm:"ชื่อ_ไทย,oneof=1 2 -3,default=2,comment='a ? $1 @b',index=ri19_3_idx"`
	F5 float64                   `orm:"primary,default=1.5"`
	F6 *uint32                   `orm:"rank,comment=50% x; -- y,index=ri19_1_idx,index=ri19_2_idx"`
	F7 *orm.JSON[map[string]int] `orm:"user"`
	F8 *float64                  `orm:"row,comment='it''s, ok'"`
	F9 *int64                    `orm:"HOSP,index=ri19_3_idx"`
}

func (Rand19V3) TableName() string { return "orm_rand order19" }

type Rand20V0 struct {
	ID int64
	F0 bool                     `orm:"x,comment='a ? $1 @b'"`
	F1 orm.JSON[map[string]int] `orm:"rank"`
	F2 *int32                   `orm:"primary"`
	F3 *string                  `orm:"ชื่อ_ไทย,enum='it''s' 'x,y',default='it''s'"`
}

func (Rand20V0) TableName() string { return "orm_rand_20" }

type Rand20V1 struct {
	ID int64
	F0 bool                     `orm:"x,comment='a ? $1 @b'"`
	F1 orm.JSON[map[string]int] `orm:"rank"`
	F2 *int32                   `orm:"primary"`
	F3 *string                  `orm:"ชื่อ_ไทย,enum='it''s' 'x,y',default='it''s'"`
	F4 int32                    `orm:"select"`
	F5 *int64                   `orm:"Mixed"`
	F6 *time.Time               `orm:"count"`
	F7 *int32                   `orm:"type_"`
}

func (Rand20V1) TableName() string { return "orm_rand_20" }

type Rand20V2 struct {
	ID  int64
	F0  bool                     `orm:"x,comment='a ? $1 @b'"`
	F1  orm.JSON[map[string]int] `orm:"rank"`
	F2  *int32                   `orm:"primary"`
	F3  *string                  `orm:"ชื่อ_ไทย,enum='it''s' 'x,y',default='it''s'"`
	F4  int32                    `orm:"select,index=ri20_2_idx"`
	F5  *int64                   `orm:"Mixed"`
	F6  *time.Time               `orm:"count"`
	F7  *int32                   `orm:"type_"`
	F8  *orm.TimeOfDay           `orm:"user"`
	F9  *uuid.UUID               `orm:"check,comment=50% x; -- y"`
	F10 *bool                    `orm:"HOSP,comment='it''s, ok'"`
}

func (Rand20V2) TableName() string { return "orm_rand_20" }

type Rand20V3 struct {
	ID  int64
	F0  bool                     `orm:"x,comment='a ? $1 @b'"`
	F1  orm.JSON[map[string]int] `orm:"rank"`
	F2  *int32                   `orm:"primary"`
	F3  *string                  `orm:"ชื่อ_ไทย,enum='it''s' 'x,y',default='it''s'"`
	F4  int32                    `orm:"select,index=ri20_2_idx"`
	F5  *int64                   `orm:"Mixed,index=ri20_3_idx:desc"`
	F6  *time.Time               `orm:"count"`
	F7  *int32                   `orm:"type_"`
	F8  *orm.TimeOfDay           `orm:"user"`
	F9  *uuid.UUID               `orm:"check,comment=50% x; -- y,index=ri20_3_idx:desc"`
	F10 *bool                    `orm:"HOSP,comment='it''s, ok',index=ri20_3_idx"`
	F11 int16                    `orm:"limit"`
	F12 *uuid.UUID               `orm:"desc,comment=ชื่อ: ไทย"`
	F13 *uuid.UUID               `orm:"name"`
}

func (Rand20V3) TableName() string { return "orm_rand_20" }

type Rand21V0 struct {
	ID int64
	F0 time.Time `orm:"x"`
	F1 int32     `db:"index" orm:"index=ri21_0_idx:desc"`
	F2 string    `orm:"limit,size=20,comment=ชื่อ: ไทย,index=ri21_0_idx"`
	F3 *uint32   `orm:"key"`
	F4 string    `orm:"a1,size=20"`
}

func (Rand21V0) TableName() string { return "orm_rand_21" }

type Rand21V1 struct {
	ID int64
	F0 time.Time      `orm:"x"`
	F1 int32          `db:"index" orm:"index=ri21_0_idx:desc"`
	F2 string         `orm:"limit,size=20,comment=ชื่อ: ไทย,index=ri21_0_idx"`
	F3 *uint32        `orm:"key"`
	F4 string         `orm:"a1,size=20"`
	F5 *orm.TimeOfDay `orm:"row,index=ri21_1_idx"`
	F6 *uuid.UUID     `orm:"values,index=ri21_1_idx"`
	F7 *orm.TimeOfDay `orm:"name"`
}

func (Rand21V1) TableName() string { return "orm_rand_21" }

type Rand21V2 struct {
	ID int64
	F0 time.Time      `orm:"x,index=ri21_2_idx"`
	F1 int32          `db:"index" orm:"index=ri21_0_idx:desc"`
	F2 string         `orm:"limit,size=20,comment=ชื่อ: ไทย,index=ri21_0_idx"`
	F3 *uint32        `orm:"key"`
	F4 string         `orm:"a1,size=20"`
	F5 *orm.TimeOfDay `orm:"row,index=ri21_1_idx"`
	F6 *uuid.UUID     `orm:"values,index=ri21_1_idx"`
	F7 *orm.TimeOfDay `orm:"name"`
	F8 *int64         `orm:"rank"`
	F9 *time.Time     `orm:"ชื่อ_ไทย"`
}

func (Rand21V2) TableName() string { return "orm_rand_21" }

type Rand21V3 struct {
	ID  int64
	F0  time.Time      `orm:"x,index=ri21_2_idx"`
	F1  int32          `db:"index" orm:"index=ri21_0_idx:desc"`
	F2  string         `orm:"limit,size=20,comment=ชื่อ: ไทย,index=ri21_0_idx"`
	F3  *uint32        `orm:"key"`
	F4  string         `orm:"a1,size=20"`
	F5  *orm.TimeOfDay `orm:"row,index=ri21_1_idx,index=ri21_3_idx"`
	F6  *uuid.UUID     `orm:"values,index=ri21_1_idx,index=ri21_3_idx"`
	F7  *orm.TimeOfDay `orm:"name"`
	F8  *int64         `orm:"rank"`
	F9  *time.Time     `orm:"ชื่อ_ไทย"`
	F10 *time.Time     `orm:"type_"`
}

func (Rand21V3) TableName() string { return "orm_rand_21" }

type Rand22V0 struct {
	ID int64
	F0 int16  `orm:"desc,default=7"`
	F1 *int64 `orm:"count,index=ri22_0_idx"`
}

func (Rand22V0) TableName() string { return "orm_rand_Mixed22" }

type Rand22V1 struct {
	ID int64
	F0 int16     `orm:"desc,default=7,index=ri22_1_idx"`
	F1 *int64    `orm:"count,index=ri22_0_idx"`
	F2 int64     `orm:"group"`
	F3 *orm.Date `orm:"Mixed"`
	F4 *uint32   `orm:"values"`
}

func (Rand22V1) TableName() string { return "orm_rand_Mixed22" }

type Rand22V2 struct {
	ID int64
	F0 int16      `orm:"desc,default=7,index=ri22_1_idx"`
	F1 *int64     `orm:"count,index=ri22_0_idx,index=ri22_2_idx"`
	F2 int64      `orm:"group"`
	F3 *orm.Date  `orm:"Mixed"`
	F4 *uint32    `orm:"values"`
	F5 bool       `orm:"limit"`
	F6 int32      `orm:"size_,comment=50% x; -- y"`
	F7 *uuid.UUID `orm:"type_,index=ri22_2_idx"`
	F8 float64    `orm:"row,default=1.5"`
}

func (Rand22V2) TableName() string { return "orm_rand_Mixed22" }

type Rand22V3 struct {
	ID  int64
	F0  int16      `orm:"desc,default=7,index=ri22_1_idx,index=ri22_3_idx:desc"`
	F1  *int64     `orm:"count,index=ri22_0_idx,index=ri22_2_idx,index=ri22_3_idx"`
	F2  int64      `orm:"group"`
	F3  *orm.Date  `orm:"Mixed"`
	F4  *uint32    `orm:"values"`
	F5  bool       `orm:"limit"`
	F6  int32      `orm:"size_,comment=50% x; -- y"`
	F7  *uuid.UUID `orm:"type_,index=ri22_2_idx,index=ri22_3_idx"`
	F8  float64    `orm:"row,default=1.5"`
	F9  uint32     `orm:"note"`
	F10 int64      `orm:"default_"`
	F11 uint32     `orm:"rank"`
}

func (Rand22V3) TableName() string { return "orm_rand_Mixed22" }

type Rand23V0 struct {
	ID int64
	F0 int64      `orm:"order,comment='a ? $1 @b',index=ri23_0_idx"`
	F1 orm.Date   `orm:"default_,comment='it''s, ok'"`
	F2 time.Time  `orm:"rank"`
	F3 bool       `orm:"ชื่อ_ไทย,index=ri23_0_idx"`
	F4 *time.Time `orm:"size_,index=ri23_0_idx:desc"`
}

func (Rand23V0) TableName() string { return "orm_rand_Mixed23" }

type Rand23V1 struct {
	ID int64
	F0 int64      `orm:"order,comment='a ? $1 @b',index=ri23_0_idx"`
	F1 orm.Date   `orm:"default_,comment='it''s, ok'"`
	F2 time.Time  `orm:"rank"`
	F3 bool       `orm:"ชื่อ_ไทย,index=ri23_0_idx"`
	F4 *time.Time `orm:"size_,index=ri23_0_idx:desc"`
	F5 *time.Time `orm:"x"`
	F6 *time.Time `orm:"primary"`
	F7 string     `orm:"from_date,size=100,comment='a ? $1 @b'"`
}

func (Rand23V1) TableName() string { return "orm_rand_Mixed23" }

type Rand23V2 struct {
	ID  int64
	F0  int64                     `orm:"order,comment='a ? $1 @b',index=ri23_0_idx"`
	F1  orm.Date                  `orm:"default_,comment='it''s, ok'"`
	F2  time.Time                 `orm:"rank"`
	F3  bool                      `orm:"ชื่อ_ไทย,index=ri23_0_idx"`
	F4  *time.Time                `orm:"size_,index=ri23_0_idx:desc"`
	F5  *time.Time                `orm:"x"`
	F6  *time.Time                `orm:"primary"`
	F7  string                    `orm:"from_date,size=100,comment='a ? $1 @b'"`
	F8  int32                     `orm:"สถานะ,default=-5"`
	F9  *uuid.UUID                `orm:"type_"`
	F10 int16                     `orm:"row,index=ri23_2_idx:desc"`
	F11 *orm.JSON[map[string]int] `orm:"user"`
}

func (Rand23V2) TableName() string { return "orm_rand_Mixed23" }

type Rand23V3 struct {
	ID  int64
	F0  int64                     `orm:"order,comment='a ? $1 @b',index=ri23_0_idx"`
	F1  orm.Date                  `orm:"default_,comment='it''s, ok'"`
	F2  time.Time                 `orm:"rank"`
	F3  bool                      `orm:"ชื่อ_ไทย,index=ri23_0_idx"`
	F4  *time.Time                `orm:"size_,index=ri23_0_idx:desc"`
	F5  *time.Time                `orm:"x,index=ri23_3_idx"`
	F6  *time.Time                `orm:"primary"`
	F7  string                    `orm:"from_date,size=100,comment='a ? $1 @b'"`
	F8  int32                     `orm:"สถานะ,default=-5"`
	F9  *uuid.UUID                `orm:"type_"`
	F10 int16                     `orm:"row,index=ri23_2_idx:desc"`
	F11 *orm.JSON[map[string]int] `orm:"user"`
	F12 int32                     `orm:"name"`
	F13 uint32                    `orm:"key"`
}

func (Rand23V3) TableName() string { return "orm_rand_Mixed23" }

type Rand24V0 struct {
	ID int64
	F0 *orm.JSON[map[string]int] `orm:"default_"`
	F1 uuid.UUID                 `orm:"สถานะ,index=ri24_0_idx"`
}

func (Rand24V0) TableName() string { return "orm_rand_24" }

type Rand24V1 struct {
	ID int64
	F0 *orm.JSON[map[string]int] `orm:"default_"`
	F1 uuid.UUID                 `orm:"สถานะ,index=ri24_0_idx"`
	F2 *bool                     `orm:"row,comment='it''s, ok'"`
	F3 *int16                    `orm:"order"`
	F4 int64                     `orm:"ชื่อ_ไทย"`
	F5 *bool                     `orm:"group"`
}

func (Rand24V1) TableName() string { return "orm_rand_24" }

type Rand24V2 struct {
	ID int64
	F0 *orm.JSON[map[string]int] `orm:"default_"`
	F1 uuid.UUID                 `orm:"สถานะ,index=ri24_0_idx,index=ri24_2_idx:desc"`
	F2 *bool                     `orm:"row,comment='it''s, ok'"`
	F3 *int16                    `orm:"order"`
	F4 int64                     `orm:"ชื่อ_ไทย"`
	F5 *bool                     `orm:"group"`
	F6 *orm.TimeOfDay            `orm:"type_,comment=50% x; -- y"`
	F7 *uuid.UUID                `orm:"limit"`
	F8 *bool                     `orm:"key,comment='a ? $1 @b'"`
	F9 int32                     `orm:"check,oneof=1 2 -3,default=2"`
}

func (Rand24V2) TableName() string { return "orm_rand_24" }

type Rand24V3 struct {
	ID  int64
	F0  *orm.JSON[map[string]int] `orm:"default_"`
	F1  uuid.UUID                 `orm:"สถานะ,index=ri24_0_idx,index=ri24_2_idx:desc"`
	F2  *bool                     `orm:"row,comment='it''s, ok'"`
	F3  *int16                    `orm:"order"`
	F4  int64                     `orm:"ชื่อ_ไทย"`
	F5  *bool                     `orm:"group"`
	F6  *orm.TimeOfDay            `orm:"type_,comment=50% x; -- y"`
	F7  *uuid.UUID                `orm:"limit"`
	F8  *bool                     `orm:"key,comment='a ? $1 @b',index=ri24_3_idx"`
	F9  int32                     `orm:"check,oneof=1 2 -3,default=2,index=ri24_3_idx:desc"`
	F10 int32                     `orm:"Mixed,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri24_3_idx"`
	F11 uint32                    `orm:"name"`
	F12 string                    `orm:"desc,size=20"`
}

func (Rand24V3) TableName() string { return "orm_rand_24" }

type Rand25V0 struct {
	ID uuid.UUID
	F0 int16                    `orm:"Mixed,oneof=1 2 -3,default=2,index=ri25_0_idx:desc"`
	F1 *int16                   `orm:"group,index=ri25_0_idx:desc"`
	F2 orm.JSON[map[string]int] `orm:"order,comment='it''s, ok'"`
}

func (Rand25V0) TableName() string { return "orm_rand order25" }

type Rand25V1 struct {
	ID uuid.UUID
	F0 int16                    `orm:"Mixed,oneof=1 2 -3,default=2,index=ri25_0_idx:desc"`
	F1 *int16                   `orm:"group,index=ri25_0_idx:desc"`
	F2 orm.JSON[map[string]int] `orm:"order,comment='it''s, ok'"`
	F3 int32                    `orm:"user,oneof=1 2 -3,default=2"`
	F4 *uuid.UUID               `orm:"values"`
	F5 *orm.Date                `db:"index"`
}

func (Rand25V1) TableName() string { return "orm_rand order25" }

type Rand25V2 struct {
	ID uuid.UUID
	F0 int16                    `orm:"Mixed,oneof=1 2 -3,default=2,index=ri25_0_idx:desc"`
	F1 *int16                   `orm:"group,index=ri25_0_idx:desc"`
	F2 orm.JSON[map[string]int] `orm:"order,comment='it''s, ok'"`
	F3 int32                    `orm:"user,oneof=1 2 -3,default=2"`
	F4 *uuid.UUID               `orm:"values,index=ri25_2_idx"`
	F5 *orm.Date                `db:"index"`
	F6 *int32                   `orm:"limit,comment='a ? $1 @b'"`
	F7 *orm.Date                `orm:"count"`
	F8 *bool                    `orm:"สถานะ,default=true,index=ri25_2_idx"`
	F9 *int64                   `orm:"select,index=ri25_2_idx"`
}

func (Rand25V2) TableName() string { return "orm_rand order25" }

type Rand25V3 struct {
	ID  uuid.UUID
	F0  int16                    `orm:"Mixed,oneof=1 2 -3,default=2,index=ri25_0_idx:desc,index=ri25_3_idx:desc"`
	F1  *int16                   `orm:"group,index=ri25_0_idx:desc"`
	F2  orm.JSON[map[string]int] `orm:"order,comment='it''s, ok'"`
	F3  int32                    `orm:"user,oneof=1 2 -3,default=2"`
	F4  *uuid.UUID               `orm:"values,index=ri25_2_idx"`
	F5  *orm.Date                `db:"index"`
	F6  *int32                   `orm:"limit,comment='a ? $1 @b'"`
	F7  *orm.Date                `orm:"count,index=ri25_3_idx:desc"`
	F8  *bool                    `orm:"สถานะ,default=true,index=ri25_2_idx"`
	F9  *int64                   `orm:"select,index=ri25_2_idx,index=ri25_3_idx"`
	F10 *time.Time               `orm:"from_date"`
	F11 int16                    `orm:"a1"`
	F12 *float64                 `orm:"size_"`
}

func (Rand25V3) TableName() string { return "orm_rand order25" }

type Rand26V0 struct {
	ID int64
	F0 int16   `orm:"select,index=ri26_0_idx"`
	F1 float64 `orm:"type_"`
}

func (Rand26V0) TableName() string { return "orm_rand_26" }

type Rand26V1 struct {
	ID int64
	F0 int16   `orm:"select,index=ri26_0_idx,index=ri26_1_idx"`
	F1 float64 `orm:"type_"`
	F2 uint32  `orm:"count,index=ri26_1_idx:desc"`
}

func (Rand26V1) TableName() string { return "orm_rand_26" }

type Rand26V2 struct {
	ID int64
	F0 int16     `orm:"select,index=ri26_0_idx,index=ri26_1_idx"`
	F1 float64   `orm:"type_"`
	F2 uint32    `orm:"count,index=ri26_1_idx:desc,index=ri26_2_idx"`
	F3 *orm.Date `orm:"user"`
}

func (Rand26V2) TableName() string { return "orm_rand_26" }

type Rand26V3 struct {
	ID int64
	F0 int16                     `orm:"select,index=ri26_0_idx,index=ri26_1_idx"`
	F1 float64                   `orm:"type_"`
	F2 uint32                    `orm:"count,index=ri26_1_idx:desc,index=ri26_2_idx,index=ri26_3_idx"`
	F3 *orm.Date                 `orm:"user"`
	F4 *orm.Date                 `orm:"key,comment='it''s, ok',index=ri26_3_idx:desc"`
	F5 *orm.JSON[map[string]int] `orm:"HOSP"`
	F6 int64                     `orm:"ชื่อ_ไทย"`
}

func (Rand26V3) TableName() string { return "orm_rand_26" }

type Rand27V0 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"x"`
	F1 bool                     `orm:"ชื่อ_ไทย"`
}

func (Rand27V0) TableName() string { return "orm_rand_27" }

type Rand27V1 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"x"`
	F1 bool                     `orm:"ชื่อ_ไทย"`
	F2 uint32                   `orm:"note"`
	F3 *float64                 `orm:"HOSP,default=-0.25"`
	F4 int64                    `orm:"from_date,index=ri27_1_idx"`
}

func (Rand27V1) TableName() string { return "orm_rand_27" }

type Rand27V2 struct {
	ID int64
	F0 orm.JSON[map[string]int]  `orm:"x"`
	F1 bool                      `orm:"ชื่อ_ไทย"`
	F2 uint32                    `orm:"note"`
	F3 *float64                  `orm:"HOSP,default=-0.25"`
	F4 int64                     `orm:"from_date,index=ri27_1_idx"`
	F5 *orm.JSON[map[string]int] `orm:"user"`
}

func (Rand27V2) TableName() string { return "orm_rand_27" }

type Rand27V3 struct {
	ID int64
	F0 orm.JSON[map[string]int]  `orm:"x"`
	F1 bool                      `orm:"ชื่อ_ไทย"`
	F2 uint32                    `orm:"note"`
	F3 *float64                  `orm:"HOSP,default=-0.25"`
	F4 int64                     `orm:"from_date,index=ri27_1_idx"`
	F5 *orm.JSON[map[string]int] `orm:"user"`
	F6 int16                     `orm:"default_,oneof=1 2 -3,default=2"`
	F7 *uuid.UUID                `orm:"count"`
	F8 string                    `orm:"rank,size=20"`
	F9 *orm.Date                 `orm:"check"`
}

func (Rand27V3) TableName() string { return "orm_rand_27" }

type Rand28V0 struct {
	ID int64
	F0 string        `orm:"x,size=20,default='x'"`
	F1 int64         `orm:"limit,index=ri28_0_idx:desc"`
	F2 bool          `orm:"order,comment='a ? $1 @b',index=ri28_0_idx"`
	F3 orm.TimeOfDay `orm:"HOSP,index=ri28_0_idx:desc"`
}

func (Rand28V0) TableName() string { return "orm_rand_28" }

type Rand28V1 struct {
	ID int64
	F0 string        `orm:"x,size=20,default='x'"`
	F1 int64         `orm:"limit,index=ri28_0_idx:desc"`
	F2 bool          `orm:"order,comment='a ? $1 @b',index=ri28_0_idx"`
	F3 orm.TimeOfDay `orm:"HOSP,index=ri28_0_idx:desc,index=ri28_1_idx:desc"`
	F4 uint32        `orm:"size_"`
	F5 int32         `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F6 *time.Time    `orm:"check,index=ri28_1_idx"`
	F7 float64       `orm:"group,default=1.5"`
}

func (Rand28V1) TableName() string { return "orm_rand_28" }

type Rand28V2 struct {
	ID int64
	F0 string        `orm:"x,size=20,default='x'"`
	F1 int64         `orm:"limit,index=ri28_0_idx:desc"`
	F2 bool          `orm:"order,comment='a ? $1 @b',index=ri28_0_idx,index=ri28_2_idx"`
	F3 orm.TimeOfDay `orm:"HOSP,index=ri28_0_idx:desc,index=ri28_1_idx:desc"`
	F4 uint32        `orm:"size_"`
	F5 int32         `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F6 *time.Time    `orm:"check,index=ri28_1_idx"`
	F7 float64       `orm:"group,default=1.5"`
	F8 float64       `db:"index"`
}

func (Rand28V2) TableName() string { return "orm_rand_28" }

type Rand28V3 struct {
	ID  int64
	F0  string        `orm:"x,size=20,default='x'"`
	F1  int64         `orm:"limit,index=ri28_0_idx:desc,index=ri28_3_idx"`
	F2  bool          `orm:"order,comment='a ? $1 @b',index=ri28_0_idx,index=ri28_2_idx"`
	F3  orm.TimeOfDay `orm:"HOSP,index=ri28_0_idx:desc,index=ri28_1_idx:desc"`
	F4  uint32        `orm:"size_"`
	F5  int32         `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F6  *time.Time    `orm:"check,index=ri28_1_idx"`
	F7  float64       `orm:"group,default=1.5"`
	F8  float64       `db:"index"`
	F9  uint32        `orm:"count"`
	F10 float64       `orm:"type_"`
	F11 bool          `orm:"name,comment='it''s, ok'"`
}

func (Rand28V3) TableName() string { return "orm_rand_28" }

type Rand29V0 struct {
	ID uuid.UUID
	F0 *uint32    `orm:"x"`
	F1 *string    `orm:"สถานะ,size=100,oneof='it''s' 'x,y',default='it''s'"`
	F2 *time.Time `orm:"key"`
}

func (Rand29V0) TableName() string { return "orm_rand_29" }

type Rand29V1 struct {
	ID uuid.UUID
	F0 *uint32                   `orm:"x"`
	F1 *string                   `orm:"สถานะ,size=100,oneof='it''s' 'x,y',default='it''s'"`
	F2 *time.Time                `orm:"key"`
	F3 string                    `orm:"a1,size=50"`
	F4 uint32                    `orm:"ชื่อ_ไทย,comment='a ? $1 @b'"`
	F5 *orm.JSON[map[string]int] `orm:"group,comment=50% x; -- y"`
	F6 int32                     `orm:"count,comment='a ? $1 @b'"`
}

func (Rand29V1) TableName() string { return "orm_rand_29" }

type Rand29V2 struct {
	ID uuid.UUID
	F0 *uint32                   `orm:"x"`
	F1 *string                   `orm:"สถานะ,size=100,oneof='it''s' 'x,y',default='it''s',index=ri29_2_idx"`
	F2 *time.Time                `orm:"key"`
	F3 string                    `orm:"a1,size=50,index=ri29_2_idx"`
	F4 uint32                    `orm:"ชื่อ_ไทย,comment='a ? $1 @b'"`
	F5 *orm.JSON[map[string]int] `orm:"group,comment=50% x; -- y"`
	F6 int32                     `orm:"count,comment='a ? $1 @b',index=ri29_2_idx:desc"`
	F7 *float64                  `orm:"values,default=1.5"`
	F8 *orm.JSON[map[string]int] `orm:"desc"`
	F9 *float64                  `orm:"type_,default=-0.25"`
}

func (Rand29V2) TableName() string { return "orm_rand_29" }

type Rand29V3 struct {
	ID  uuid.UUID
	F0  *uint32                   `orm:"x,index=ri29_3_idx:desc"`
	F1  *string                   `orm:"สถานะ,size=100,oneof='it''s' 'x,y',default='it''s',index=ri29_2_idx"`
	F2  *time.Time                `orm:"key"`
	F3  string                    `orm:"a1,size=50,index=ri29_2_idx"`
	F4  uint32                    `orm:"ชื่อ_ไทย,comment='a ? $1 @b'"`
	F5  *orm.JSON[map[string]int] `orm:"group,comment=50% x; -- y"`
	F6  int32                     `orm:"count,comment='a ? $1 @b',index=ri29_2_idx:desc"`
	F7  *float64                  `orm:"values,default=1.5"`
	F8  *orm.JSON[map[string]int] `orm:"desc"`
	F9  *float64                  `orm:"type_,default=-0.25"`
	F10 uint32                    `orm:"HOSP"`
	F11 *uuid.UUID                `orm:"order"`
	F12 int16                     `orm:"rank,default=7"`
	F13 *orm.JSON[map[string]int] `orm:"check"`
}

func (Rand29V3) TableName() string { return "orm_rand_29" }

type Rand30V0 struct {
	ID uuid.UUID
	F0 int32   `orm:"order,default=-5,comment=ชื่อ: ไทย,index=ri30_0_idx"`
	F1 float64 `orm:"a1"`
}

func (Rand30V0) TableName() string { return "orm_rand_30" }

type Rand30V1 struct {
	ID uuid.UUID
	F0 int32      `orm:"order,default=-5,comment=ชื่อ: ไทย,index=ri30_0_idx"`
	F1 float64    `orm:"a1"`
	F2 bool       `orm:"HOSP,default=true"`
	F3 *bool      `orm:"สถานะ,index=ri30_1_idx:desc"`
	F4 *uuid.UUID `orm:"type_"`
}

func (Rand30V1) TableName() string { return "orm_rand_30" }

type Rand30V2 struct {
	ID uuid.UUID
	F0 int32      `orm:"order,default=-5,comment=ชื่อ: ไทย,index=ri30_0_idx,index=ri30_2_idx"`
	F1 float64    `orm:"a1"`
	F2 bool       `orm:"HOSP,default=true"`
	F3 *bool      `orm:"สถานะ,index=ri30_1_idx:desc"`
	F4 *uuid.UUID `orm:"type_"`
	F5 *uuid.UUID `db:"index" orm:"comment='a ? $1 @b'"`
	F6 int16      `orm:"row,index=ri30_2_idx:desc"`
}

func (Rand30V2) TableName() string { return "orm_rand_30" }

type Rand30V3 struct {
	ID uuid.UUID
	F0 int32      `orm:"order,default=-5,comment=ชื่อ: ไทย,index=ri30_0_idx,index=ri30_2_idx"`
	F1 float64    `orm:"a1"`
	F2 bool       `orm:"HOSP,default=true"`
	F3 *bool      `orm:"สถานะ,index=ri30_1_idx:desc"`
	F4 *uuid.UUID `orm:"type_"`
	F5 *uuid.UUID `db:"index" orm:"comment='a ? $1 @b'"`
	F6 int16      `orm:"row,index=ri30_2_idx:desc"`
	F7 *uuid.UUID `orm:"Mixed,index=ri30_3_idx"`
}

func (Rand30V3) TableName() string { return "orm_rand_30" }

type Rand31V0 struct {
	ID int64
	F0 uint32  `orm:"Mixed,comment=50% x; -- y,index=ri31_0_idx:desc"`
	F1 *string `orm:"limit,size=20,index=ri31_0_idx"`
}

func (Rand31V0) TableName() string { return "orm_rand_31" }

type Rand31V1 struct {
	ID int64
	F0 uint32                    `orm:"Mixed,comment=50% x; -- y,index=ri31_0_idx:desc"`
	F1 *string                   `orm:"limit,size=20,index=ri31_0_idx"`
	F2 *orm.JSON[map[string]int] `db:"index"`
	F3 float64                   `orm:"type_"`
	F4 int16                     `orm:"size_"`
}

func (Rand31V1) TableName() string { return "orm_rand_31" }

type Rand31V2 struct {
	ID int64
	F0 uint32                    `orm:"Mixed,comment=50% x; -- y,index=ri31_0_idx:desc"`
	F1 *string                   `orm:"limit,size=20,index=ri31_0_idx"`
	F2 *orm.JSON[map[string]int] `db:"index"`
	F3 float64                   `orm:"type_"`
	F4 int16                     `orm:"size_"`
	F5 *float64                  `orm:"row,default=-0.25"`
	F6 *time.Time                `orm:"select"`
	F7 *string                   `orm:"a1,size=100,oneof='a' 'b',default='a'"`
	F8 *orm.Date                 `orm:"group,comment='it''s, ok',unique=ri31_2_idx"`
}

func (Rand31V2) TableName() string { return "orm_rand_31" }

type Rand31V3 struct {
	ID  int64
	F0  uint32                    `orm:"Mixed,comment=50% x; -- y,index=ri31_0_idx:desc"`
	F1  *string                   `orm:"limit,size=20,index=ri31_0_idx"`
	F2  *orm.JSON[map[string]int] `db:"index"`
	F3  float64                   `orm:"type_"`
	F4  int16                     `orm:"size_"`
	F5  *float64                  `orm:"row,default=-0.25"`
	F6  *time.Time                `orm:"select"`
	F7  *string                   `orm:"a1,size=100,oneof='a' 'b',default='a'"`
	F8  *orm.Date                 `orm:"group,comment='it''s, ok',unique=ri31_2_idx"`
	F9  *uuid.UUID                `orm:"ชื่อ_ไทย"`
	F10 bool                      `orm:"values"`
	F11 *uuid.UUID                `orm:"default_,comment=ชื่อ: ไทย"`
	F12 *int64                    `orm:"สถานะ,comment='it''s, ok'"`
}

func (Rand31V3) TableName() string { return "orm_rand_31" }

type Rand32V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 int16   `orm:"order,default=-5"`
	F1 *string `orm:"ชื่อ_ไทย,size=100,comment='it''s, ok'"`
	F2 string  `orm:"count,size=50,comment='it''s, ok'"`
	F3 bool    `orm:"primary"`
}

func (Rand32V0) TableName() string { return "orm_rand order32" }

type Rand32V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 int16      `orm:"order,default=-5"`
	F1 *string    `orm:"ชื่อ_ไทย,size=100,comment='it''s, ok',index=ri32_1_idx"`
	F2 string     `orm:"count,size=50,comment='it''s, ok'"`
	F3 bool       `orm:"primary,index=ri32_1_idx"`
	F4 *time.Time `orm:"size_,comment='a ? $1 @b'"`
}

func (Rand32V1) TableName() string { return "orm_rand order32" }

type Rand32V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int16                     `orm:"order,default=-5,index=ri32_2_idx"`
	F1 *string                   `orm:"ชื่อ_ไทย,size=100,comment='it''s, ok',index=ri32_1_idx"`
	F2 string                    `orm:"count,size=50,comment='it''s, ok',index=ri32_2_idx:desc"`
	F3 bool                      `orm:"primary,index=ri32_1_idx"`
	F4 *time.Time                `orm:"size_,comment='a ? $1 @b'"`
	F5 *uuid.UUID                `orm:"key"`
	F6 int16                     `orm:"values,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri32_2_idx:desc"`
	F7 *orm.JSON[map[string]int] `orm:"select"`
}

func (Rand32V2) TableName() string { return "orm_rand order32" }

type Rand32V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  int16                     `orm:"order,default=-5,index=ri32_2_idx"`
	F1  *string                   `orm:"ชื่อ_ไทย,size=100,comment='it''s, ok',index=ri32_1_idx"`
	F2  string                    `orm:"count,size=50,comment='it''s, ok',index=ri32_2_idx:desc"`
	F3  bool                      `orm:"primary,index=ri32_1_idx"`
	F4  *time.Time                `orm:"size_,comment='a ? $1 @b'"`
	F5  *uuid.UUID                `orm:"key"`
	F6  int16                     `orm:"values,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri32_2_idx:desc"`
	F7  *orm.JSON[map[string]int] `orm:"select"`
	F8  *time.Time                `orm:"สถานะ"`
	F9  int64                     `orm:"row"`
	F10 *orm.Date                 `orm:"default_"`
}

func (Rand32V3) TableName() string { return "orm_rand order32" }

type Rand33V0 struct {
	ID int64
	F0 *float64 `orm:"HOSP,default=-0.25"`
	F1 []byte   `orm:"group"`
}

func (Rand33V0) TableName() string { return "orm_rand_33" }

type Rand33V1 struct {
	ID int64
	F0 *float64   `orm:"HOSP,default=-0.25"`
	F1 []byte     `orm:"group"`
	F2 *time.Time `orm:"note,unique=ri33_1_idx"`
	F3 *float64   `orm:"user,default=-0.25"`
}

func (Rand33V1) TableName() string { return "orm_rand_33" }

type Rand33V2 struct {
	ID int64
	F0 *float64   `orm:"HOSP,default=-0.25"`
	F1 []byte     `orm:"group"`
	F2 *time.Time `orm:"note,unique=ri33_1_idx,index=ri33_2_idx"`
	F3 *float64   `orm:"user,default=-0.25"`
	F4 string     `orm:"limit,size=50,default='it''s',comment=50% x; -- y"`
	F5 string     `orm:"rank,size=100,default=''"`
	F6 bool       `orm:"count,comment=ชื่อ: ไทย"`
}

func (Rand33V2) TableName() string { return "orm_rand_33" }

type Rand33V3 struct {
	ID int64
	F0 *float64   `orm:"HOSP,default=-0.25"`
	F1 []byte     `orm:"group"`
	F2 *time.Time `orm:"note,unique=ri33_1_idx,index=ri33_2_idx"`
	F3 *float64   `orm:"user,default=-0.25"`
	F4 string     `orm:"limit,size=50,default='it''s',comment=50% x; -- y"`
	F5 string     `orm:"rank,size=100,default=''"`
	F6 bool       `orm:"count,comment=ชื่อ: ไทย,index=ri33_3_idx:desc"`
	F7 *int32     `orm:"row"`
}

func (Rand33V3) TableName() string { return "orm_rand_33" }

type Rand34V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 []byte  `orm:"order,comment='a ? $1 @b'"`
	F1 float64 `orm:"สถานะ"`
}

func (Rand34V0) TableName() string { return "orm_rand_34" }

type Rand34V1 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 []byte  `orm:"order,comment='a ? $1 @b'"`
	F1 float64 `orm:"สถานะ"`
	F2 string  `orm:"count,size=100,oneof='a' 'b',default='a'"`
	F3 int32   `orm:"a1"`
}

func (Rand34V1) TableName() string { return "orm_rand_34" }

type Rand34V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 []byte     `orm:"order,comment='a ? $1 @b'"`
	F1 float64    `orm:"สถานะ"`
	F2 string     `orm:"count,size=100,oneof='a' 'b',default='a'"`
	F3 int32      `orm:"a1,index=ri34_2_idx"`
	F4 *uuid.UUID `orm:"default_"`
}

func (Rand34V2) TableName() string { return "orm_rand_34" }

type Rand34V3 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 []byte     `orm:"order,comment='a ? $1 @b'"`
	F1 float64    `orm:"สถานะ"`
	F2 string     `orm:"count,size=100,oneof='a' 'b',default='a'"`
	F3 int32      `orm:"a1,index=ri34_2_idx"`
	F4 *uuid.UUID `orm:"default_,index=ri34_3_idx"`
	F5 uint32     `orm:"size_,index=ri34_3_idx"`
}

func (Rand34V3) TableName() string { return "orm_rand_34" }

type Rand35V0 struct {
	ID int64
	F0 int32          `orm:"Mixed,oneof=1 2 -3,default=2,index=ri35_0_idx:desc"`
	F1 *orm.TimeOfDay `orm:"select,index=ri35_0_idx:desc"`
}

func (Rand35V0) TableName() string { return "orm_rand_35" }

type Rand35V1 struct {
	ID int64
	F0 int32                     `orm:"Mixed,oneof=1 2 -3,default=2,index=ri35_0_idx:desc,index=ri35_1_idx:desc"`
	F1 *orm.TimeOfDay            `orm:"select,index=ri35_0_idx:desc"`
	F2 *orm.JSON[map[string]int] `orm:"default_"`
	F3 *time.Time                `db:"index"`
	F4 bool                      `orm:"limit,default=false"`
	F5 *uuid.UUID                `orm:"from_date,index=ri35_1_idx"`
}

func (Rand35V1) TableName() string { return "orm_rand_35" }

type Rand35V2 struct {
	ID int64
	F0 int32                     `orm:"Mixed,oneof=1 2 -3,default=2,index=ri35_0_idx:desc,index=ri35_1_idx:desc"`
	F1 *orm.TimeOfDay            `orm:"select,index=ri35_0_idx:desc"`
	F2 *orm.JSON[map[string]int] `orm:"default_"`
	F3 *time.Time                `db:"index"`
	F4 bool                      `orm:"limit,default=false"`
	F5 *uuid.UUID                `orm:"from_date,index=ri35_1_idx"`
	F6 *bool                     `orm:"user"`
	F7 uint32                    `orm:"HOSP,comment='a ? $1 @b'"`
	F8 bool                      `orm:"rank"`
	F9 *orm.TimeOfDay            `orm:"a1"`
}

func (Rand35V2) TableName() string { return "orm_rand_35" }

type Rand35V3 struct {
	ID  int64
	F0  int32                     `orm:"Mixed,oneof=1 2 -3,default=2,index=ri35_0_idx:desc,index=ri35_1_idx:desc"`
	F1  *orm.TimeOfDay            `orm:"select,index=ri35_0_idx:desc"`
	F2  *orm.JSON[map[string]int] `orm:"default_"`
	F3  *time.Time                `db:"index"`
	F4  bool                      `orm:"limit,default=false"`
	F5  *uuid.UUID                `orm:"from_date,index=ri35_1_idx"`
	F6  *bool                     `orm:"user"`
	F7  uint32                    `orm:"HOSP,comment='a ? $1 @b'"`
	F8  bool                      `orm:"rank"`
	F9  *orm.TimeOfDay            `orm:"a1"`
	F10 int32                     `orm:"primary,oneof=1 2 -3,default=2,comment='it''s, ok'"`
	F11 *int32                    `orm:"note,comment=50% x; -- y"`
	F12 *int64                    `orm:"type_,index=ri35_3_idx"`
	F13 *orm.TimeOfDay            `orm:"ชื่อ_ไทย,comment='a ? $1 @b'"`
}

func (Rand35V3) TableName() string { return "orm_rand_35" }

type Rand36V0 struct {
	ID int64
	F0 int64         `orm:"user,comment='it''s, ok',index=ri36_0_idx"`
	F1 *int16        `orm:"limit,oneof=1 2 -3,default=2,index=ri36_0_idx:desc"`
	F2 orm.TimeOfDay `orm:"size_,index=ri36_0_idx"`
}

func (Rand36V0) TableName() string { return "orm_rand_36" }

type Rand36V1 struct {
	ID int64
	F0 int64         `orm:"user,comment='it''s, ok',index=ri36_0_idx,index=ri36_1_idx"`
	F1 *int16        `orm:"limit,oneof=1 2 -3,default=2,index=ri36_0_idx:desc"`
	F2 orm.TimeOfDay `orm:"size_,index=ri36_0_idx"`
	F3 *bool         `orm:"row,default=true"`
	F4 *int64        `orm:"type_,index=ri36_1_idx"`
}

func (Rand36V1) TableName() string { return "orm_rand_36" }

type Rand36V2 struct {
	ID int64
	F0 int64         `orm:"user,comment='it''s, ok',index=ri36_0_idx,index=ri36_1_idx"`
	F1 *int16        `orm:"limit,oneof=1 2 -3,default=2,index=ri36_0_idx:desc"`
	F2 orm.TimeOfDay `orm:"size_,index=ri36_0_idx"`
	F3 *bool         `orm:"row,default=true"`
	F4 *int64        `orm:"type_,index=ri36_1_idx"`
	F5 *bool         `orm:"rank"`
	F6 int64         `orm:"group"`
}

func (Rand36V2) TableName() string { return "orm_rand_36" }

type Rand36V3 struct {
	ID  int64
	F0  int64         `orm:"user,comment='it''s, ok',index=ri36_0_idx,index=ri36_1_idx"`
	F1  *int16        `orm:"limit,oneof=1 2 -3,default=2,index=ri36_0_idx:desc"`
	F2  orm.TimeOfDay `orm:"size_,index=ri36_0_idx"`
	F3  *bool         `orm:"row,default=true"`
	F4  *int64        `orm:"type_,index=ri36_1_idx"`
	F5  *bool         `orm:"rank"`
	F6  int64         `orm:"group"`
	F7  *int32        `orm:"a1,default=-5"`
	F8  bool          `orm:"key,default=false"`
	F9  *time.Time    `orm:"from_date"`
	F10 *orm.Date     `orm:"default_"`
}

func (Rand36V3) TableName() string { return "orm_rand_36" }

type Rand37V0 struct {
	ID uuid.UUID
	F0 bool      `orm:"desc,default=false"`
	F1 *orm.Date `orm:"HOSP"`
	F2 orm.Date  `db:"index"`
}

func (Rand37V0) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V1 struct {
	ID uuid.UUID
	F0 bool      `orm:"desc,default=false"`
	F1 *orm.Date `orm:"HOSP"`
	F2 orm.Date  `db:"index"`
	F3 *int16    `orm:"group"`
	F4 *int64    `orm:"check"`
	F5 int16     `orm:"user,comment=50% x; -- y"`
}

func (Rand37V1) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V2 struct {
	ID uuid.UUID
	F0 bool                      `orm:"desc,default=false"`
	F1 *orm.Date                 `orm:"HOSP"`
	F2 orm.Date                  `db:"index"`
	F3 *int16                    `orm:"group"`
	F4 *int64                    `orm:"check"`
	F5 int16                     `orm:"user,comment=50% x; -- y"`
	F6 int64                     `orm:"default_"`
	F7 *orm.JSON[map[string]int] `orm:"order,comment=50% x; -- y"`
}

func (Rand37V2) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V3 struct {
	ID uuid.UUID
	F0 bool                      `orm:"desc,default=false"`
	F1 *orm.Date                 `orm:"HOSP"`
	F2 orm.Date                  `db:"index"`
	F3 *int16                    `orm:"group"`
	F4 *int64                    `orm:"check"`
	F5 int16                     `orm:"user,comment=50% x; -- y"`
	F6 int64                     `orm:"default_"`
	F7 *orm.JSON[map[string]int] `orm:"order,comment=50% x; -- y"`
	F8 uint32                    `orm:"x"`
	F9 *time.Time                `orm:"from_date"`
}

func (Rand37V3) TableName() string { return "orm_rand_ตาราง37" }

type Rand38V0 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 *orm.TimeOfDay `db:"index" orm:"index=ri38_0_idx:desc"`
	F1 *time.Time     `orm:"values,index=ri38_0_idx"`
	F2 uint32         `orm:"HOSP"`
}

func (Rand38V0) TableName() string { return "orm_rand_38" }

type Rand38V1 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 *orm.TimeOfDay `db:"index" orm:"index=ri38_0_idx:desc"`
	F1 *time.Time     `orm:"values,index=ri38_0_idx"`
	F2 uint32         `orm:"HOSP"`
	F3 *orm.TimeOfDay `orm:"primary,index=ri38_1_idx"`
	F4 float64        `orm:"user"`
	F5 *int32         `orm:"group,comment='it''s, ok'"`
	F6 *int32         `orm:"order"`
}

func (Rand38V1) TableName() string { return "orm_rand_38" }

type Rand38V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.TimeOfDay            `db:"index" orm:"index=ri38_0_idx:desc"`
	F1 *time.Time                `orm:"values,index=ri38_0_idx"`
	F2 uint32                    `orm:"HOSP"`
	F3 *orm.TimeOfDay            `orm:"primary,index=ri38_1_idx,index=ri38_2_idx"`
	F4 float64                   `orm:"user"`
	F5 *int32                    `orm:"group,comment='it''s, ok'"`
	F6 *int32                    `orm:"order"`
	F7 *orm.Date                 `orm:"key,comment=50% x; -- y,index=ri38_2_idx"`
	F8 *orm.JSON[map[string]int] `orm:"limit,comment='a ? $1 @b'"`
}

func (Rand38V2) TableName() string { return "orm_rand_38" }

type Rand38V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  *orm.TimeOfDay            `db:"index" orm:"index=ri38_0_idx:desc"`
	F1  *time.Time                `orm:"values,index=ri38_0_idx"`
	F2  uint32                    `orm:"HOSP"`
	F3  *orm.TimeOfDay            `orm:"primary,index=ri38_1_idx,index=ri38_2_idx"`
	F4  float64                   `orm:"user"`
	F5  *int32                    `orm:"group,comment='it''s, ok'"`
	F6  *int32                    `orm:"order"`
	F7  *orm.Date                 `orm:"key,comment=50% x; -- y,index=ri38_2_idx"`
	F8  *orm.JSON[map[string]int] `orm:"limit,comment='a ? $1 @b'"`
	F9  float64                   `orm:"note"`
	F10 uint32                    `orm:"rank,comment='a ? $1 @b'"`
}

func (Rand38V3) TableName() string { return "orm_rand_38" }

type Rand39V0 struct {
	ID int64
	F0 int32                    `orm:"name,oneof=1 2 -3,default=2"`
	F1 orm.JSON[map[string]int] `orm:"row"`
	F2 *float64                 `orm:"Mixed"`
	F3 int64                    `orm:"check,index=ri39_0_idx:desc"`
}

func (Rand39V0) TableName() string { return "orm_rand_ตาราง39" }

type Rand39V1 struct {
	ID int64
	F0 int32                     `orm:"name,oneof=1 2 -3,default=2"`
	F1 orm.JSON[map[string]int]  `orm:"row"`
	F2 *float64                  `orm:"Mixed"`
	F3 int64                     `orm:"check,index=ri39_0_idx:desc"`
	F4 *orm.TimeOfDay            `orm:"a1,comment=50% x; -- y"`
	F5 *int64                    `orm:"user"`
	F6 *orm.TimeOfDay            `orm:"group,comment=ชื่อ: ไทย"`
	F7 *orm.JSON[map[string]int] `orm:"note,comment=ชื่อ: ไทย"`
}

func (Rand39V1) TableName() string { return "orm_rand_ตาราง39" }

type Rand39V2 struct {
	ID  int64
	F0  int32                     `orm:"name,oneof=1 2 -3,default=2"`
	F1  orm.JSON[map[string]int]  `orm:"row"`
	F2  *float64                  `orm:"Mixed"`
	F3  int64                     `orm:"check,index=ri39_0_idx:desc"`
	F4  *orm.TimeOfDay            `orm:"a1,comment=50% x; -- y,index=ri39_2_idx:desc"`
	F5  *int64                    `orm:"user,index=ri39_2_idx"`
	F6  *orm.TimeOfDay            `orm:"group,comment=ชื่อ: ไทย"`
	F7  *orm.JSON[map[string]int] `orm:"note,comment=ชื่อ: ไทย"`
	F8  uint32                    `orm:"from_date"`
	F9  *int64                    `orm:"default_"`
	F10 *time.Time                `orm:"rank"`
}

func (Rand39V2) TableName() string { return "orm_rand_ตาราง39" }

type Rand39V3 struct {
	ID  int64
	F0  int32                     `orm:"name,oneof=1 2 -3,default=2"`
	F1  orm.JSON[map[string]int]  `orm:"row"`
	F2  *float64                  `orm:"Mixed"`
	F3  int64                     `orm:"check,index=ri39_0_idx:desc"`
	F4  *orm.TimeOfDay            `orm:"a1,comment=50% x; -- y,index=ri39_2_idx:desc"`
	F5  *int64                    `orm:"user,index=ri39_2_idx"`
	F6  *orm.TimeOfDay            `orm:"group,comment=ชื่อ: ไทย"`
	F7  *orm.JSON[map[string]int] `orm:"note,comment=ชื่อ: ไทย"`
	F8  uint32                    `orm:"from_date"`
	F9  *int64                    `orm:"default_"`
	F10 *time.Time                `orm:"rank"`
	F11 *orm.Date                 `orm:"type_,comment='it''s, ok'"`
	F12 *time.Time                `orm:"values,comment='a ? $1 @b'"`
}

func (Rand39V3) TableName() string { return "orm_rand_ตาราง39" }

type Rand40V0 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,index=ri40_0_idx"`
	F1 *int32     `orm:"HOSP,oneof=1 2 -3,default=2,comment=50% x; -- y"`
	F2 *uuid.UUID `orm:"row,index=ri40_0_idx"`
}

func (Rand40V0) TableName() string { return "orm_rand_40" }

type Rand40V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 *int32     `orm:"key,index=ri40_0_idx"`
	F1 *int32     `orm:"HOSP,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri40_1_idx:desc"`
	F2 *uuid.UUID `orm:"row,index=ri40_0_idx"`
	F3 *uuid.UUID `orm:"สถานะ"`
	F4 bool       `orm:"Mixed"`
	F5 float64    `db:"index"`
	F6 *int16     `orm:"values"`
}

func (Rand40V1) TableName() string { return "orm_rand_40" }

type Rand40V2 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  *int32         `orm:"key,index=ri40_0_idx,index=ri40_2_idx"`
	F1  *int32         `orm:"HOSP,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri40_1_idx:desc"`
	F2  *uuid.UUID     `orm:"row,index=ri40_0_idx"`
	F3  *uuid.UUID     `orm:"สถานะ"`
	F4  bool           `orm:"Mixed,index=ri40_2_idx"`
	F5  float64        `db:"index"`
	F6  *int16         `orm:"values"`
	F7  *time.Time     `orm:"user"`
	F8  int64          `orm:"from_date"`
	F9  int64          `orm:"check"`
	F10 *orm.TimeOfDay `orm:"default_,index=ri40_2_idx:desc"`
}

func (Rand40V2) TableName() string { return "orm_rand_40" }

type Rand40V3 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  *int32         `orm:"key,index=ri40_0_idx,index=ri40_2_idx"`
	F1  *int32         `orm:"HOSP,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri40_1_idx:desc"`
	F2  *uuid.UUID     `orm:"row,index=ri40_0_idx"`
	F3  *uuid.UUID     `orm:"สถานะ"`
	F4  bool           `orm:"Mixed,index=ri40_2_idx"`
	F5  float64        `db:"index"`
	F6  *int16         `orm:"values"`
	F7  *time.Time     `orm:"user"`
	F8  int64          `orm:"from_date"`
	F9  int64          `orm:"check"`
	F10 *orm.TimeOfDay `orm:"default_,index=ri40_2_idx:desc"`
	F11 int32          `orm:"order,default=7"`
	F12 *orm.TimeOfDay `orm:"name,comment='it''s, ok'"`
}

func (Rand40V3) TableName() string { return "orm_rand_40" }

type Rand41V0 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 *int64        `orm:"size_,comment=50% x; -- y"`
	F1 uuid.UUID     `orm:"Mixed"`
	F2 uint32        `orm:"note"`
	F3 orm.TimeOfDay `orm:"key,comment='it''s, ok'"`
	F4 *string       `orm:"group,enum='it''s' 'x,y',default='it''s'"`
}

func (Rand41V0) TableName() string { return "orm_rand_41" }

type Rand41V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *int64                    `orm:"size_,comment=50% x; -- y"`
	F1 uuid.UUID                 `orm:"Mixed"`
	F2 uint32                    `orm:"note,index=ri41_1_idx"`
	F3 orm.TimeOfDay             `orm:"key,comment='it''s, ok',index=ri41_1_idx"`
	F4 *string                   `orm:"group,enum='it''s' 'x,y',default='it''s'"`
	F5 *int16                    `orm:"a1,oneof=1 2 -3,default=2"`
	F6 *int64                    `orm:"count"`
	F7 *orm.JSON[map[string]int] `orm:"x"`
	F8 *int16                    `orm:"order,index=ri41_1_idx"`
}

func (Rand41V1) TableName() string { return "orm_rand_41" }

type Rand41V2 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  *int64                    `orm:"size_,comment=50% x; -- y"`
	F1  uuid.UUID                 `orm:"Mixed"`
	F2  uint32                    `orm:"note,index=ri41_1_idx"`
	F3  orm.TimeOfDay             `orm:"key,comment='it''s, ok',index=ri41_1_idx,index=ri41_2_idx"`
	F4  *string                   `orm:"group,enum='it''s' 'x,y',default='it''s'"`
	F5  *int16                    `orm:"a1,oneof=1 2 -3,default=2"`
	F6  *int64                    `orm:"count"`
	F7  *orm.JSON[map[string]int] `orm:"x"`
	F8  *int16                    `orm:"order,index=ri41_1_idx"`
	F9  *uuid.UUID                `orm:"type_,comment='it''s, ok'"`
	F10 string                    `orm:"default_,size=100,default='x'"`
	F11 *orm.JSON[map[string]int] `orm:"ชื่อ_ไทย"`
}

func (Rand41V2) TableName() string { return "orm_rand_41" }

type Rand41V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  *int64                    `orm:"size_,comment=50% x; -- y"`
	F1  uuid.UUID                 `orm:"Mixed"`
	F2  uint32                    `orm:"note,index=ri41_1_idx"`
	F3  orm.TimeOfDay             `orm:"key,comment='it''s, ok',index=ri41_1_idx,index=ri41_2_idx"`
	F4  *string                   `orm:"group,enum='it''s' 'x,y',default='it''s'"`
	F5  *int16                    `orm:"a1,oneof=1 2 -3,default=2"`
	F6  *int64                    `orm:"count"`
	F7  *orm.JSON[map[string]int] `orm:"x"`
	F8  *int16                    `orm:"order,index=ri41_1_idx"`
	F9  *uuid.UUID                `orm:"type_,comment='it''s, ok'"`
	F10 string                    `orm:"default_,size=100,default='x'"`
	F11 *orm.JSON[map[string]int] `orm:"ชื่อ_ไทย"`
	F12 *time.Time                `orm:"desc,comment=ชื่อ: ไทย"`
	F13 int64                     `orm:"name,comment=50% x; -- y"`
}

func (Rand41V3) TableName() string { return "orm_rand_41" }

type Rand42V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 int32   `orm:"count,default=7,index=ri42_0_idx"`
	F1 bool    `orm:"name,default=true,index=ri42_0_idx"`
	F2 float64 `orm:"size_"`
}

func (Rand42V0) TableName() string { return "orm_rand_ตาราง42" }

type Rand42V1 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 int32   `orm:"count,default=7,index=ri42_0_idx"`
	F1 bool    `orm:"name,default=true,index=ri42_0_idx,index=ri42_1_idx"`
	F2 float64 `orm:"size_"`
	F3 bool    `orm:"from_date"`
}

func (Rand42V1) TableName() string { return "orm_rand_ตาราง42" }

type Rand42V2 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 int32          `orm:"count,default=7,index=ri42_0_idx,index=ri42_2_idx"`
	F1 bool           `orm:"name,default=true,index=ri42_0_idx,index=ri42_1_idx,index=ri42_2_idx"`
	F2 float64        `orm:"size_"`
	F3 bool           `orm:"from_date"`
	F4 *time.Time     `orm:"primary,index=ri42_2_idx:desc"`
	F5 *orm.TimeOfDay `orm:"desc"`
}

func (Rand42V2) TableName() string { return "orm_rand_ตาราง42" }

type Rand42V3 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 int32          `orm:"count,default=7,index=ri42_0_idx,index=ri42_2_idx"`
	F1 bool           `orm:"name,default=true,index=ri42_0_idx,index=ri42_1_idx,index=ri42_2_idx"`
	F2 float64        `orm:"size_"`
	F3 bool           `orm:"from_date"`
	F4 *time.Time     `orm:"primary,index=ri42_2_idx:desc"`
	F5 *orm.TimeOfDay `orm:"desc"`
	F6 *float64       `orm:"rank,comment=ชื่อ: ไทย"`
	F7 *orm.TimeOfDay `orm:"user"`
	F8 *time.Time     `orm:"note"`
	F9 *uuid.UUID     `orm:"values"`
}

func (Rand42V3) TableName() string { return "orm_rand_ตาราง42" }

type Rand43V0 struct {
	ID uuid.UUID
	F0 int16    `orm:"row,index=ri43_0_idx"`
	F1 orm.Date `orm:"type_,index=ri43_0_idx:desc"`
}

func (Rand43V0) TableName() string { return "orm_rand_43" }

type Rand43V1 struct {
	ID uuid.UUID
	F0 int16    `orm:"row,index=ri43_0_idx"`
	F1 orm.Date `orm:"type_,index=ri43_0_idx:desc,index=ri43_1_idx"`
	F2 int64    `orm:"name,index=ri43_1_idx:desc"`
	F3 float64  `orm:"x"`
}

func (Rand43V1) TableName() string { return "orm_rand_43" }

type Rand43V2 struct {
	ID uuid.UUID
	F0 int16     `orm:"row,index=ri43_0_idx"`
	F1 orm.Date  `orm:"type_,index=ri43_0_idx:desc,index=ri43_1_idx"`
	F2 int64     `orm:"name,index=ri43_1_idx:desc"`
	F3 float64   `orm:"x"`
	F4 bool      `orm:"size_,index=ri43_2_idx"`
	F5 *orm.Date `orm:"ชื่อ_ไทย,comment='it''s, ok'"`
}

func (Rand43V2) TableName() string { return "orm_rand_43" }

type Rand43V3 struct {
	ID uuid.UUID
	F0 int16      `orm:"row,index=ri43_0_idx"`
	F1 orm.Date   `orm:"type_,index=ri43_0_idx:desc,index=ri43_1_idx"`
	F2 int64      `orm:"name,index=ri43_1_idx:desc,index=ri43_3_idx:desc"`
	F3 float64    `orm:"x"`
	F4 bool       `orm:"size_,index=ri43_2_idx"`
	F5 *orm.Date  `orm:"ชื่อ_ไทย,comment='it''s, ok'"`
	F6 *uuid.UUID `orm:"default_"`
}

func (Rand43V3) TableName() string { return "orm_rand_43" }

type Rand44V0 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 []byte        `orm:"rank"`
	F1 []byte        `orm:"สถานะ,comment=ชื่อ: ไทย"`
	F2 uint32        `orm:"size_"`
	F3 float64       `orm:"a1,default=1.5"`
	F4 orm.TimeOfDay `orm:"note,comment='it''s, ok'"`
}

func (Rand44V0) TableName() string { return "orm_rand_44" }

type Rand44V1 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 []byte        `orm:"rank"`
	F1 []byte        `orm:"สถานะ,comment=ชื่อ: ไทย"`
	F2 uint32        `orm:"size_"`
	F3 float64       `orm:"a1,default=1.5"`
	F4 orm.TimeOfDay `orm:"note,comment='it''s, ok'"`
	F5 uint32        `orm:"type_"`
	F6 uint32        `orm:"row"`
}

func (Rand44V1) TableName() string { return "orm_rand_44" }

type Rand44V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 []byte                    `orm:"rank"`
	F1 []byte                    `orm:"สถานะ,comment=ชื่อ: ไทย"`
	F2 uint32                    `orm:"size_"`
	F3 float64                   `orm:"a1,default=1.5"`
	F4 orm.TimeOfDay             `orm:"note,comment='it''s, ok',index=ri44_2_idx:desc"`
	F5 uint32                    `orm:"type_"`
	F6 uint32                    `orm:"row,index=ri44_2_idx"`
	F7 *orm.TimeOfDay            `orm:"default_"`
	F8 *orm.JSON[map[string]int] `orm:"count"`
}

func (Rand44V2) TableName() string { return "orm_rand_44" }

type Rand44V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 []byte                    `orm:"rank"`
	F1 []byte                    `orm:"สถานะ,comment=ชื่อ: ไทย"`
	F2 uint32                    `orm:"size_"`
	F3 float64                   `orm:"a1,default=1.5"`
	F4 orm.TimeOfDay             `orm:"note,comment='it''s, ok',index=ri44_2_idx:desc"`
	F5 uint32                    `orm:"type_"`
	F6 uint32                    `orm:"row,index=ri44_2_idx"`
	F7 *orm.TimeOfDay            `orm:"default_,index=ri44_3_idx:desc"`
	F8 *orm.JSON[map[string]int] `orm:"count"`
	F9 *orm.TimeOfDay            `orm:"user"`
}

func (Rand44V3) TableName() string { return "orm_rand_44" }

type Rand45V0 struct {
	ID int64
	F0 orm.TimeOfDay `orm:"size_,comment=50% x; -- y,index=ri45_0_idx"`
	F1 orm.Date      `orm:"สถานะ,index=ri45_0_idx"`
	F2 *float64      `db:"index" orm:"default=-0.25"`
}

func (Rand45V0) TableName() string { return "orm_rand_ตาราง45" }

type Rand45V1 struct {
	ID int64
	F0 orm.TimeOfDay `orm:"size_,comment=50% x; -- y,index=ri45_0_idx"`
	F1 orm.Date      `orm:"สถานะ,index=ri45_0_idx"`
	F2 *float64      `db:"index" orm:"default=-0.25"`
	F3 bool          `orm:"group"`
	F4 int16         `orm:"row,oneof=1 2 -3,default=2"`
	F5 *time.Time    `orm:"count,comment=ชื่อ: ไทย,unique=ri45_1_idx"`
}

func (Rand45V1) TableName() string { return "orm_rand_ตาราง45" }

type Rand45V2 struct {
	ID int64
	F0 orm.TimeOfDay `orm:"size_,comment=50% x; -- y,index=ri45_0_idx,index=ri45_2_idx"`
	F1 orm.Date      `orm:"สถานะ,index=ri45_0_idx,index=ri45_2_idx"`
	F2 *float64      `db:"index" orm:"default=-0.25"`
	F3 bool          `orm:"group,index=ri45_2_idx"`
	F4 int16         `orm:"row,oneof=1 2 -3,default=2"`
	F5 *time.Time    `orm:"count,comment=ชื่อ: ไทย,unique=ri45_1_idx"`
	F6 int32         `orm:"Mixed,default=0"`
	F7 *time.Time    `orm:"x,comment='it''s, ok'"`
}

func (Rand45V2) TableName() string { return "orm_rand_ตาราง45" }

type Rand45V3 struct {
	ID int64
	F0 orm.TimeOfDay `orm:"size_,comment=50% x; -- y,index=ri45_0_idx,index=ri45_2_idx"`
	F1 orm.Date      `orm:"สถานะ,index=ri45_0_idx,index=ri45_2_idx"`
	F2 *float64      `db:"index" orm:"default=-0.25"`
	F3 bool          `orm:"group,index=ri45_2_idx,index=ri45_3_idx"`
	F4 int16         `orm:"row,oneof=1 2 -3,default=2,index=ri45_3_idx"`
	F5 *time.Time    `orm:"count,comment=ชื่อ: ไทย,unique=ri45_1_idx,index=ri45_3_idx:desc"`
	F6 int32         `orm:"Mixed,default=0"`
	F7 *time.Time    `orm:"x,comment='it''s, ok'"`
	F8 string        `orm:"HOSP,size=20"`
	F9 *int16        `orm:"rank"`
}

func (Rand45V3) TableName() string { return "orm_rand_ตาราง45" }

type Rand46V0 struct {
	ID int64
	F0 orm.TimeOfDay `orm:"user"`
	F1 *orm.Date     `orm:"x,index=ri46_0_idx"`
	F2 time.Time     `orm:"สถานะ"`
	F3 int16         `orm:"values"`
}

func (Rand46V0) TableName() string { return "orm_rand_46" }

type Rand46V1 struct {
	ID int64
	F0 orm.TimeOfDay             `orm:"user,index=ri46_1_idx"`
	F1 *orm.Date                 `orm:"x,index=ri46_0_idx"`
	F2 time.Time                 `orm:"สถานะ"`
	F3 int16                     `orm:"values"`
	F4 *bool                     `orm:"desc"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
	F6 *time.Time                `orm:"row"`
	F7 *time.Time                `orm:"default_,comment='a ? $1 @b'"`
}

func (Rand46V1) TableName() string { return "orm_rand_46" }

type Rand46V2 struct {
	ID int64
	F0 orm.TimeOfDay             `orm:"user,index=ri46_1_idx"`
	F1 *orm.Date                 `orm:"x,index=ri46_0_idx"`
	F2 time.Time                 `orm:"สถานะ,index=ri46_2_idx:desc"`
	F3 int16                     `orm:"values"`
	F4 *bool                     `orm:"desc"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
	F6 *time.Time                `orm:"row,index=ri46_2_idx"`
	F7 *time.Time                `orm:"default_,comment='a ? $1 @b',index=ri46_2_idx"`
	F8 *uint32                   `orm:"name"`
}

func (Rand46V2) TableName() string { return "orm_rand_46" }

type Rand46V3 struct {
	ID  int64
	F0  orm.TimeOfDay             `orm:"user,index=ri46_1_idx"`
	F1  *orm.Date                 `orm:"x,index=ri46_0_idx,index=ri46_3_idx"`
	F2  time.Time                 `orm:"สถานะ,index=ri46_2_idx:desc"`
	F3  int16                     `orm:"values"`
	F4  *bool                     `orm:"desc"`
	F5  *orm.JSON[map[string]int] `orm:"primary"`
	F6  *time.Time                `orm:"row,index=ri46_2_idx"`
	F7  *time.Time                `orm:"default_,comment='a ? $1 @b',index=ri46_2_idx,index=ri46_3_idx"`
	F8  *uint32                   `orm:"name"`
	F9  *orm.Date                 `orm:"key"`
	F10 string                    `orm:"type_,size=50"`
	F11 *uint32                   `orm:"limit"`
}

func (Rand46V3) TableName() string { return "orm_rand_46" }

type Rand47V0 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"key,index=ri47_0_idx:desc"`
	F1 *orm.JSON[map[string]int] `orm:"x,comment=50% x; -- y"`
}

func (Rand47V0) TableName() string { return "orm_rand_47" }

type Rand47V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"key,index=ri47_0_idx:desc,index=ri47_1_idx"`
	F1 *orm.JSON[map[string]int] `orm:"x,comment=50% x; -- y"`
	F2 bool                      `orm:"values,index=ri47_1_idx"`
}

func (Rand47V1) TableName() string { return "orm_rand_47" }

type Rand47V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"key,index=ri47_0_idx:desc,index=ri47_1_idx"`
	F1 *orm.JSON[map[string]int] `orm:"x,comment=50% x; -- y"`
	F2 bool                      `orm:"values,index=ri47_1_idx"`
	F3 int64                     `orm:"ชื่อ_ไทย"`
}

func (Rand47V2) TableName() string { return "orm_rand_47" }

type Rand47V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"key,index=ri47_0_idx:desc,index=ri47_1_idx"`
	F1 *orm.JSON[map[string]int] `orm:"x,comment=50% x; -- y"`
	F2 bool                      `orm:"values,index=ri47_1_idx"`
	F3 int64                     `orm:"ชื่อ_ไทย,index=ri47_3_idx"`
	F4 int32                     `orm:"desc"`
}

func (Rand47V3) TableName() string { return "orm_rand_47" }

type Rand48V0 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay `orm:"values"`
	F1 int32         `orm:"สถานะ,comment='a ? $1 @b'"`
	F2 orm.Date      `orm:"primary,index=ri48_0_idx"`
	F3 bool          `orm:"HOSP,index=ri48_0_idx:desc"`
	F4 time.Time     `orm:"Mixed,index=ri48_0_idx:desc"`
}

func (Rand48V0) TableName() string { return "orm_rand_48" }

type Rand48V1 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay `orm:"values,index=ri48_1_idx"`
	F1 int32         `orm:"สถานะ,comment='a ? $1 @b'"`
	F2 orm.Date      `orm:"primary,index=ri48_0_idx"`
	F3 bool          `orm:"HOSP,index=ri48_0_idx:desc"`
	F4 time.Time     `orm:"Mixed,index=ri48_0_idx:desc"`
	F5 *int64        `orm:"limit"`
}

func (Rand48V1) TableName() string { return "orm_rand_48" }

type Rand48V2 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay `orm:"values,index=ri48_1_idx"`
	F1 int32         `orm:"สถานะ,comment='a ? $1 @b',index=ri48_2_idx:desc"`
	F2 orm.Date      `orm:"primary,index=ri48_0_idx"`
	F3 bool          `orm:"HOSP,index=ri48_0_idx:desc"`
	F4 time.Time     `orm:"Mixed,index=ri48_0_idx:desc"`
	F5 *int64        `orm:"limit"`
	F6 *bool         `orm:"note,default=false"`
}

func (Rand48V2) TableName() string { return "orm_rand_48" }

type Rand48V3 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay             `orm:"values,index=ri48_1_idx"`
	F1 int32                     `orm:"สถานะ,comment='a ? $1 @b',index=ri48_2_idx:desc"`
	F2 orm.Date                  `orm:"primary,index=ri48_0_idx"`
	F3 bool                      `orm:"HOSP,index=ri48_0_idx:desc"`
	F4 time.Time                 `orm:"Mixed,index=ri48_0_idx:desc"`
	F5 *int64                    `orm:"limit"`
	F6 *bool                     `orm:"note,default=false"`
	F7 int64                     `orm:"ชื่อ_ไทย,index=ri48_3_idx:desc"`
	F8 *orm.JSON[map[string]int] `orm:"order,comment=ชื่อ: ไทย"`
}

func (Rand48V3) TableName() string { return "orm_rand_48" }

type Rand49V0 struct {
	ID uuid.UUID
	F0 string `orm:"ชื่อ_ไทย,size=20,index=ri49_0_idx"`
	F1 *int16 `orm:"note,index=ri49_0_idx:desc"`
	F2 uint32 `orm:"สถานะ"`
}

func (Rand49V0) TableName() string { return "orm_rand_49" }

type Rand49V1 struct {
	ID uuid.UUID
	F0 string     `orm:"ชื่อ_ไทย,size=20,index=ri49_0_idx"`
	F1 *int16     `orm:"note,index=ri49_0_idx:desc"`
	F2 uint32     `orm:"สถานะ"`
	F3 *time.Time `db:"index"`
	F4 *orm.Date  `orm:"count,comment='it''s, ok'"`
}

func (Rand49V1) TableName() string { return "orm_rand_49" }

type Rand49V2 struct {
	ID uuid.UUID
	F0 string     `orm:"ชื่อ_ไทย,size=20,index=ri49_0_idx,index=ri49_2_idx"`
	F1 *int16     `orm:"note,index=ri49_0_idx:desc"`
	F2 uint32     `orm:"สถานะ"`
	F3 *time.Time `db:"index"`
	F4 *orm.Date  `orm:"count,comment='it''s, ok'"`
	F5 string     `orm:"row,enum='a' 'b',default='a',index=ri49_2_idx"`
	F6 uint32     `orm:"default_,comment=ชื่อ: ไทย,index=ri49_2_idx"`
	F7 *string    `orm:"primary,size=20"`
	F8 *time.Time `orm:"desc"`
}

func (Rand49V2) TableName() string { return "orm_rand_49" }

type Rand49V3 struct {
	ID  uuid.UUID
	F0  string     `orm:"ชื่อ_ไทย,size=20,index=ri49_0_idx,index=ri49_2_idx"`
	F1  *int16     `orm:"note,index=ri49_0_idx:desc"`
	F2  uint32     `orm:"สถานะ"`
	F3  *time.Time `db:"index"`
	F4  *orm.Date  `orm:"count,comment='it''s, ok'"`
	F5  string     `orm:"row,enum='a' 'b',default='a',index=ri49_2_idx"`
	F6  uint32     `orm:"default_,comment=ชื่อ: ไทย,index=ri49_2_idx"`
	F7  *string    `orm:"primary,size=20"`
	F8  *time.Time `orm:"desc"`
	F9  *orm.Date  `orm:"HOSP"`
	F10 *time.Time `orm:"values"`
}

func (Rand49V3) TableName() string { return "orm_rand_49" }

type Rand50V0 struct {
	ID int64
	F0 *int64  `orm:"name"`
	F1 *int16  `orm:"HOSP,default=0,comment=ชื่อ: ไทย,index=ri50_0_idx"`
	F2 *uint32 `orm:"row"`
}

func (Rand50V0) TableName() string { return "orm_rand_50" }

type Rand50V1 struct {
	ID int64
	F0 *int64    `orm:"name"`
	F1 *int16    `orm:"HOSP,default=0,comment=ชื่อ: ไทย,index=ri50_0_idx"`
	F2 *uint32   `orm:"row"`
	F3 *int16    `orm:"ชื่อ_ไทย,comment='it''s, ok'"`
	F4 int32     `orm:"user,default=0,index=ri50_1_idx:desc"`
	F5 *orm.Date `orm:"check,index=ri50_1_idx:desc"`
	F6 float64   `orm:"from_date"`
}

func (Rand50V1) TableName() string { return "orm_rand_50" }

type Rand50V2 struct {
	ID int64
	F0 *int64    `orm:"name"`
	F1 *int16    `orm:"HOSP,default=0,comment=ชื่อ: ไทย,index=ri50_0_idx"`
	F2 *uint32   `orm:"row,index=ri50_2_idx"`
	F3 *int16    `orm:"ชื่อ_ไทย,comment='it''s, ok',index=ri50_2_idx"`
	F4 int32     `orm:"user,default=0,index=ri50_1_idx:desc"`
	F5 *orm.Date `orm:"check,index=ri50_1_idx:desc"`
	F6 float64   `orm:"from_date"`
	F7 *orm.Date `orm:"values"`
}

func (Rand50V2) TableName() string { return "orm_rand_50" }

type Rand50V3 struct {
	ID int64
	F0 *int64    `orm:"name"`
	F1 *int16    `orm:"HOSP,default=0,comment=ชื่อ: ไทย,index=ri50_0_idx"`
	F2 *uint32   `orm:"row,index=ri50_2_idx"`
	F3 *int16    `orm:"ชื่อ_ไทย,comment='it''s, ok',index=ri50_2_idx"`
	F4 int32     `orm:"user,default=0,index=ri50_1_idx:desc,index=ri50_3_idx"`
	F5 *orm.Date `orm:"check,index=ri50_1_idx:desc,index=ri50_3_idx:desc"`
	F6 float64   `orm:"from_date"`
	F7 *orm.Date `orm:"values"`
	F8 *int16    `orm:"group,default=0,comment=ชื่อ: ไทย,index=ri50_3_idx"`
}

func (Rand50V3) TableName() string { return "orm_rand_50" }

type Rand51V0 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay `orm:"order,index=ri51_0_idx"`
	F1 *time.Time    `orm:"limit,comment='it''s, ok',index=ri51_0_idx"`
	F2 time.Time     `orm:"type_,comment=ชื่อ: ไทย,index=ri51_0_idx"`
}

func (Rand51V0) TableName() string { return "orm_rand_Mixed51" }

type Rand51V1 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay  `orm:"order,index=ri51_0_idx"`
	F1 *time.Time     `orm:"limit,comment='it''s, ok',index=ri51_0_idx"`
	F2 time.Time      `orm:"type_,comment=ชื่อ: ไทย,index=ri51_0_idx"`
	F3 bool           `orm:"count,default=false"`
	F4 *orm.TimeOfDay `db:"index"`
}

func (Rand51V1) TableName() string { return "orm_rand_Mixed51" }

type Rand51V2 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay  `orm:"order,index=ri51_0_idx"`
	F1 *time.Time     `orm:"limit,comment='it''s, ok',index=ri51_0_idx"`
	F2 time.Time      `orm:"type_,comment=ชื่อ: ไทย,index=ri51_0_idx"`
	F3 bool           `orm:"count,default=false"`
	F4 *orm.TimeOfDay `db:"index"`
	F5 *int32         `orm:"row,oneof=1 2 -3,default=2"`
	F6 *orm.Date      `orm:"Mixed,comment='a ? $1 @b'"`
	F7 *orm.Date      `orm:"default_"`
}

func (Rand51V2) TableName() string { return "orm_rand_Mixed51" }

type Rand51V3 struct {
	ID uuid.UUID
	F0 orm.TimeOfDay  `orm:"order,index=ri51_0_idx"`
	F1 *time.Time     `orm:"limit,comment='it''s, ok',index=ri51_0_idx"`
	F2 time.Time      `orm:"type_,comment=ชื่อ: ไทย,index=ri51_0_idx"`
	F3 bool           `orm:"count,default=false"`
	F4 *orm.TimeOfDay `db:"index"`
	F5 *int32         `orm:"row,oneof=1 2 -3,default=2"`
	F6 *orm.Date      `orm:"Mixed,comment='a ? $1 @b'"`
	F7 *orm.Date      `orm:"default_"`
	F8 int64          `orm:"desc,index=ri51_3_idx"`
	F9 int16          `orm:"from_date,oneof=1 2 -3,default=2"`
}

func (Rand51V3) TableName() string { return "orm_rand_Mixed51" }

type Rand52V0 struct {
	ID int64
	F0 bool           `orm:"check,default=false,comment=50% x; -- y,index=ri52_0_idx"`
	F1 *orm.TimeOfDay `orm:"size_"`
	F2 orm.TimeOfDay  `orm:"สถานะ,index=ri52_0_idx"`
	F3 int32          `orm:"limit,comment='a ? $1 @b',index=ri52_0_idx:desc"`
	F4 []byte         `orm:"name"`
}

func (Rand52V0) TableName() string { return "orm_rand_52" }

type Rand52V1 struct {
	ID int64
	F0 bool           `orm:"check,default=false,comment=50% x; -- y,index=ri52_0_idx,index=ri52_1_idx"`
	F1 *orm.TimeOfDay `orm:"size_"`
	F2 orm.TimeOfDay  `orm:"สถานะ,index=ri52_0_idx"`
	F3 int32          `orm:"limit,comment='a ? $1 @b',index=ri52_0_idx:desc"`
	F4 []byte         `orm:"name"`
	F5 int16          `orm:"order,default=-5,comment='it''s, ok'"`
	F6 *string        `orm:"from_date,size=50"`
	F7 *int64         `orm:"a1"`
}

func (Rand52V1) TableName() string { return "orm_rand_52" }

type Rand52V2 struct {
	ID int64
	F0 bool           `orm:"check,default=false,comment=50% x; -- y,index=ri52_0_idx,index=ri52_1_idx"`
	F1 *orm.TimeOfDay `orm:"size_"`
	F2 orm.TimeOfDay  `orm:"สถานะ,index=ri52_0_idx"`
	F3 int32          `orm:"limit,comment='a ? $1 @b',index=ri52_0_idx:desc"`
	F4 []byte         `orm:"name"`
	F5 int16          `orm:"order,default=-5,comment='it''s, ok'"`
	F6 *string        `orm:"from_date,size=50"`
	F7 *int64         `orm:"a1"`
	F8 bool           `orm:"primary"`
	F9 int64          `orm:"user"`
}

func (Rand52V2) TableName() string { return "orm_rand_52" }

type Rand52V3 struct {
	ID  int64
	F0  bool           `orm:"check,default=false,comment=50% x; -- y,index=ri52_0_idx,index=ri52_1_idx"`
	F1  *orm.TimeOfDay `orm:"size_"`
	F2  orm.TimeOfDay  `orm:"สถานะ,index=ri52_0_idx"`
	F3  int32          `orm:"limit,comment='a ? $1 @b',index=ri52_0_idx:desc"`
	F4  []byte         `orm:"name"`
	F5  int16          `orm:"order,default=-5,comment='it''s, ok'"`
	F6  *string        `orm:"from_date,size=50"`
	F7  *int64         `orm:"a1"`
	F8  bool           `orm:"primary"`
	F9  int64          `orm:"user"`
	F10 *orm.Date      `orm:"HOSP"`
	F11 *bool          `orm:"Mixed,default=true"`
	F12 uint32         `orm:"x"`
	F13 string         `orm:"note,size=100"`
}

func (Rand52V3) TableName() string { return "orm_rand_52" }

type Rand53V0 struct {
	ID uuid.UUID
	F0 int64     `orm:"check,index=ri53_0_idx:desc"`
	F1 *orm.Date `orm:"limit,index=ri53_0_idx:desc"`
	F2 *int64    `orm:"ชื่อ_ไทย,comment=ชื่อ: ไทย"`
}

func (Rand53V0) TableName() string { return "orm_rand_53" }

type Rand53V1 struct {
	ID uuid.UUID
	F0 int64      `orm:"check,index=ri53_0_idx:desc"`
	F1 *orm.Date  `orm:"limit,index=ri53_0_idx:desc,index=ri53_1_idx:desc"`
	F2 *int64     `orm:"ชื่อ_ไทย,comment=ชื่อ: ไทย"`
	F3 int64      `orm:"สถานะ"`
	F4 *uuid.UUID `db:"index"`
	F5 *uuid.UUID `orm:"note"`
	F6 bool       `orm:"size_,default=false"`
}

func (Rand53V1) TableName() string { return "orm_rand_53" }

type Rand53V2 struct {
	ID uuid.UUID
	F0 int64                     `orm:"check,index=ri53_0_idx:desc,index=ri53_2_idx"`
	F1 *orm.Date                 `orm:"limit,index=ri53_0_idx:desc,index=ri53_1_idx:desc"`
	F2 *int64                    `orm:"ชื่อ_ไทย,comment=ชื่อ: ไทย"`
	F3 int64                     `orm:"สถานะ,index=ri53_2_idx"`
	F4 *uuid.UUID                `db:"index"`
	F5 *uuid.UUID                `orm:"note"`
	F6 bool                      `orm:"size_,default=false"`
	F7 *orm.JSON[map[string]int] `orm:"user"`
	F8 *orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F9 int64                     `orm:"primary"`
}

func (Rand53V2) TableName() string { return "orm_rand_53" }

type Rand53V3 struct {
	ID  uuid.UUID
	F0  int64                     `orm:"check,index=ri53_0_idx:desc,index=ri53_2_idx"`
	F1  *orm.Date                 `orm:"limit,index=ri53_0_idx:desc,index=ri53_1_idx:desc"`
	F2  *int64                    `orm:"ชื่อ_ไทย,comment=ชื่อ: ไทย"`
	F3  int64                     `orm:"สถานะ,index=ri53_2_idx"`
	F4  *uuid.UUID                `db:"index"`
	F5  *uuid.UUID                `orm:"note"`
	F6  bool                      `orm:"size_,default=false"`
	F7  *orm.JSON[map[string]int] `orm:"user"`
	F8  *orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F9  int64                     `orm:"primary"`
	F10 int32                     `orm:"key,oneof=1 2 -3,default=2"`
}

func (Rand53V3) TableName() string { return "orm_rand_53" }

type Rand54V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 []byte  `orm:"order,comment=ชื่อ: ไทย"`
	F1 *string `orm:"key,size=100,unique=ri54_0_idx"`
}

func (Rand54V0) TableName() string { return "orm_rand_54" }

type Rand54V1 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 []byte  `orm:"order,comment=ชื่อ: ไทย"`
	F1 *string `orm:"key,size=100,unique=ri54_0_idx"`
	F2 bool    `orm:"desc,default=false"`
	F3 string  `orm:"name,size=20,comment='it''s, ok'"`
	F4 float64 `orm:"count,default=-0.25"`
	F5 int16   `orm:"values"`
}

func (Rand54V1) TableName() string { return "orm_rand_54" }

type Rand54V2 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 []byte         `orm:"order,comment=ชื่อ: ไทย"`
	F1 *string        `orm:"key,size=100,unique=ri54_0_idx,index=ri54_2_idx"`
	F2 bool           `orm:"desc,default=false"`
	F3 string         `orm:"name,size=20,comment='it''s, ok'"`
	F4 float64        `orm:"count,default=-0.25"`
	F5 int16          `orm:"values,index=ri54_2_idx"`
	F6 int64          `orm:"HOSP"`
	F7 *orm.TimeOfDay `orm:"check,comment=50% x; -- y,index=ri54_2_idx"`
	F8 uint32         `orm:"select"`
}

func (Rand54V2) TableName() string { return "orm_rand_54" }

type Rand54V3 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 []byte         `orm:"order,comment=ชื่อ: ไทย"`
	F1 *string        `orm:"key,size=100,unique=ri54_0_idx,index=ri54_2_idx,index=ri54_3_idx:desc"`
	F2 bool           `orm:"desc,default=false,index=ri54_3_idx"`
	F3 string         `orm:"name,size=20,comment='it''s, ok'"`
	F4 float64        `orm:"count,default=-0.25"`
	F5 int16          `orm:"values,index=ri54_2_idx"`
	F6 int64          `orm:"HOSP,index=ri54_3_idx"`
	F7 *orm.TimeOfDay `orm:"check,comment=50% x; -- y,index=ri54_2_idx"`
	F8 uint32         `orm:"select"`
	F9 int32          `orm:"group,oneof=1 2 -3,default=2"`
}

func (Rand54V3) TableName() string { return "orm_rand_54" }

type Rand55V0 struct {
	ID uuid.UUID
	F0 string     `orm:"default_,size=20,comment=50% x; -- y"`
	F1 int64      `orm:"user"`
	F2 *time.Time `orm:"HOSP,index=ri55_0_idx:desc"`
}

func (Rand55V0) TableName() string { return "orm_rand_ตาราง55" }

type Rand55V1 struct {
	ID uuid.UUID
	F0 string         `orm:"default_,size=20,comment=50% x; -- y,index=ri55_1_idx:desc"`
	F1 int64          `orm:"user,index=ri55_1_idx"`
	F2 *time.Time     `orm:"HOSP,index=ri55_0_idx:desc"`
	F3 *orm.TimeOfDay `orm:"a1,comment='a ? $1 @b',index=ri55_1_idx"`
	F4 string         `orm:"size_,size=100,oneof='ก' 'ข ค',default='ก',comment=50% x; -- y"`
}

func (Rand55V1) TableName() string { return "orm_rand_ตาราง55" }

type Rand55V2 struct {
	ID uuid.UUID
	F0 string         `orm:"default_,size=20,comment=50% x; -- y,index=ri55_1_idx:desc"`
	F1 int64          `orm:"user,index=ri55_1_idx"`
	F2 *time.Time     `orm:"HOSP,index=ri55_0_idx:desc,index=ri55_2_idx"`
	F3 *orm.TimeOfDay `orm:"a1,comment='a ? $1 @b',index=ri55_1_idx,index=ri55_2_idx"`
	F4 string         `orm:"size_,size=100,oneof='ก' 'ข ค',default='ก',comment=50% x; -- y"`
	F5 *uint32        `db:"index"`
	F6 string         `orm:"check,size=50,default='',comment='it''s, ok'"`
	F7 *orm.TimeOfDay `orm:"count"`
}

func (Rand55V2) TableName() string { return "orm_rand_ตาราง55" }

type Rand55V3 struct {
	ID uuid.UUID
	F0 string         `orm:"default_,size=20,comment=50% x; -- y,index=ri55_1_idx:desc,index=ri55_3_idx"`
	F1 int64          `orm:"user,index=ri55_1_idx"`
	F2 *time.Time     `orm:"HOSP,index=ri55_0_idx:desc,index=ri55_2_idx"`
	F3 *orm.TimeOfDay `orm:"a1,comment='a ? $1 @b',index=ri55_1_idx,index=ri55_2_idx"`
	F4 string         `orm:"size_,size=100,oneof='ก' 'ข ค',default='ก',comment=50% x; -- y"`
	F5 *uint32        `db:"index" orm:"index=ri55_3_idx:desc"`
	F6 string         `orm:"check,size=50,default='',comment='it''s, ok'"`
	F7 *orm.TimeOfDay `orm:"count"`
	F8 uint32         `orm:"note"`
	F9 *time.Time     `orm:"x"`
}

func (Rand55V3) TableName() string { return "orm_rand_ตาราง55" }

type Rand56V0 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 orm.TimeOfDay `orm:"desc,index=ri56_0_idx"`
	F1 int16         `orm:"note,index=ri56_0_idx"`
	F2 string        `orm:"check,size=50,comment=50% x; -- y"`
	F3 uuid.UUID     `orm:"key"`
	F4 uint32        `orm:"order"`
}

func (Rand56V0) TableName() string { return "orm_rand_56" }

type Rand56V1 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 orm.TimeOfDay `orm:"desc,index=ri56_0_idx,index=ri56_1_idx"`
	F1 int16         `orm:"note,index=ri56_0_idx,index=ri56_1_idx:desc"`
	F2 string        `orm:"check,size=50,comment=50% x; -- y"`
	F3 uuid.UUID     `orm:"key"`
	F4 uint32        `orm:"order"`
	F5 *orm.Date     `orm:"a1,index=ri56_1_idx"`
}

func (Rand56V1) TableName() string { return "orm_rand_56" }

type Rand56V2 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 orm.TimeOfDay `orm:"desc,index=ri56_0_idx,index=ri56_1_idx"`
	F1 int16         `orm:"note,index=ri56_0_idx,index=ri56_1_idx:desc"`
	F2 string        `orm:"check,size=50,comment=50% x; -- y,index=ri56_2_idx"`
	F3 uuid.UUID     `orm:"key,index=ri56_2_idx:desc"`
	F4 uint32        `orm:"order"`
	F5 *orm.Date     `orm:"a1,index=ri56_1_idx"`
	F6 int16         `orm:"x,default=0"`
	F7 *int64        `orm:"rank"`
	F8 *int16        `orm:"group,oneof=1 2 -3,default=2,index=ri56_2_idx"`
	F9 *time.Time    `orm:"default_"`
}

func (Rand56V2) TableName() string { return "orm_rand_56" }

type Rand56V3 struct {
	Ka  string        `orm:"pk,size=10"`
	Kb  int32         `orm:"pk"`
	F0  orm.TimeOfDay `orm:"desc,index=ri56_0_idx,index=ri56_1_idx"`
	F1  int16         `orm:"note,index=ri56_0_idx,index=ri56_1_idx:desc"`
	F2  string        `orm:"check,size=50,comment=50% x; -- y,index=ri56_2_idx"`
	F3  uuid.UUID     `orm:"key,index=ri56_2_idx:desc"`
	F4  uint32        `orm:"order"`
	F5  *orm.Date     `orm:"a1,index=ri56_1_idx"`
	F6  int16         `orm:"x,default=0"`
	F7  *int64        `orm:"rank"`
	F8  *int16        `orm:"group,oneof=1 2 -3,default=2,index=ri56_2_idx"`
	F9  *time.Time    `orm:"default_"`
	F10 *int16        `orm:"สถานะ,comment=ชื่อ: ไทย"`
	F11 *orm.Date     `orm:"user,comment='a ? $1 @b'"`
}

func (Rand56V3) TableName() string { return "orm_rand_56" }

type Rand57V0 struct {
	ID int64
	F0 *float64  `orm:"default_"`
	F1 uuid.UUID `orm:"สถานะ,index=ri57_0_idx:desc"`
}

func (Rand57V0) TableName() string { return "orm_rand_Mixed57" }

type Rand57V1 struct {
	ID int64
	F0 *float64       `orm:"default_"`
	F1 uuid.UUID      `orm:"สถานะ,index=ri57_0_idx:desc"`
	F2 *orm.TimeOfDay `orm:"row"`
	F3 *int32         `orm:"limit"`
	F4 *orm.TimeOfDay `orm:"select,comment='it''s, ok'"`
}

func (Rand57V1) TableName() string { return "orm_rand_Mixed57" }

type Rand57V2 struct {
	ID int64
	F0 *float64       `orm:"default_"`
	F1 uuid.UUID      `orm:"สถานะ,index=ri57_0_idx:desc,index=ri57_2_idx"`
	F2 *orm.TimeOfDay `orm:"row"`
	F3 *int32         `orm:"limit,index=ri57_2_idx"`
	F4 *orm.TimeOfDay `orm:"select,comment='it''s, ok'"`
	F5 int32          `orm:"key,index=ri57_2_idx:desc"`
	F6 float64        `orm:"rank"`
}

func (Rand57V2) TableName() string { return "orm_rand_Mixed57" }

type Rand57V3 struct {
	ID int64
	F0 *float64                  `orm:"default_"`
	F1 uuid.UUID                 `orm:"สถานะ,index=ri57_0_idx:desc,index=ri57_2_idx"`
	F2 *orm.TimeOfDay            `orm:"row"`
	F3 *int32                    `orm:"limit,index=ri57_2_idx"`
	F4 *orm.TimeOfDay            `orm:"select,comment='it''s, ok'"`
	F5 int32                     `orm:"key,index=ri57_2_idx:desc,index=ri57_3_idx"`
	F6 float64                   `orm:"rank"`
	F7 *orm.JSON[map[string]int] `orm:"count"`
	F8 *uuid.UUID                `orm:"a1,comment='a ? $1 @b'"`
	F9 *orm.JSON[map[string]int] `db:"index"`
}

func (Rand57V3) TableName() string { return "orm_rand_Mixed57" }

type Rand58V0 struct {
	ID uuid.UUID
	F0 float64    `orm:"user"`
	F1 orm.Date   `orm:"key,index=ri58_0_idx"`
	F2 *orm.Date  `orm:"row,index=ri58_0_idx"`
	F3 *time.Time `orm:"rank,index=ri58_0_idx"`
}

func (Rand58V0) TableName() string { return "orm_rand order58" }

type Rand58V1 struct {
	ID uuid.UUID
	F0 float64                   `orm:"user"`
	F1 orm.Date                  `orm:"key,index=ri58_0_idx,index=ri58_1_idx"`
	F2 *orm.Date                 `orm:"row,index=ri58_0_idx"`
	F3 *time.Time                `orm:"rank,index=ri58_0_idx"`
	F4 int64                     `orm:"values"`
	F5 *orm.Date                 `orm:"group,index=ri58_1_idx"`
	F6 *orm.JSON[map[string]int] `db:"index" orm:"comment='it''s, ok'"`
	F7 *bool                     `orm:"count,default=false"`
}

func (Rand58V1) TableName() string { return "orm_rand order58" }

type Rand58V2 struct {
	ID uuid.UUID
	F0 float64                   `orm:"user"`
	F1 orm.Date                  `orm:"key,index=ri58_0_idx,index=ri58_1_idx,index=ri58_2_idx"`
	F2 *orm.Date                 `orm:"row,index=ri58_0_idx"`
	F3 *time.Time                `orm:"rank,index=ri58_0_idx"`
	F4 int64                     `orm:"values"`
	F5 *orm.Date                 `orm:"group,index=ri58_1_idx"`
	F6 *orm.JSON[map[string]int] `db:"index" orm:"comment='it''s, ok'"`
	F7 *bool                     `orm:"count,default=false"`
	F8 *uuid.UUID                `orm:"Mixed,comment=50% x; -- y"`
}

func (Rand58V2) TableName() string { return "orm_rand order58" }

type Rand58V3 struct {
	ID uuid.UUID
	F0 float64                   `orm:"user"`
	F1 orm.Date                  `orm:"key,index=ri58_0_idx,index=ri58_1_idx,index=ri58_2_idx"`
	F2 *orm.Date                 `orm:"row,index=ri58_0_idx,index=ri58_3_idx"`
	F3 *time.Time                `orm:"rank,index=ri58_0_idx"`
	F4 int64                     `orm:"values"`
	F5 *orm.Date                 `orm:"group,index=ri58_1_idx"`
	F6 *orm.JSON[map[string]int] `db:"index" orm:"comment='it''s, ok'"`
	F7 *bool                     `orm:"count,default=false,index=ri58_3_idx:desc"`
	F8 *uuid.UUID                `orm:"Mixed,comment=50% x; -- y"`
	F9 *time.Time                `orm:"order"`
}

func (Rand58V3) TableName() string { return "orm_rand order58" }

type Rand59V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 uuid.UUID `orm:"note"`
	F1 *int64    `orm:"select,index=ri59_0_idx:desc"`
}

func (Rand59V0) TableName() string { return "orm_rand_59" }

type Rand59V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 uuid.UUID                 `orm:"note"`
	F1 *int64                    `orm:"select,index=ri59_0_idx:desc,index=ri59_1_idx"`
	F2 *orm.JSON[map[string]int] `orm:"size_"`
	F3 *int64                    `orm:"HOSP"`
	F4 *uuid.UUID                `orm:"สถานะ,index=ri59_1_idx:desc"`
	F5 int64                     `orm:"group"`
}

func (Rand59V1) TableName() string { return "orm_rand_59" }

type Rand59V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 uuid.UUID                 `orm:"note"`
	F1 *int64                    `orm:"select,index=ri59_0_idx:desc,index=ri59_1_idx"`
	F2 *orm.JSON[map[string]int] `orm:"size_"`
	F3 *int64                    `orm:"HOSP"`
	F4 *uuid.UUID                `orm:"สถานะ,index=ri59_1_idx:desc"`
	F5 int64                     `orm:"group,index=ri59_2_idx:desc"`
	F6 float64                   `orm:"a1,default=1.5"`
	F7 *time.Time                `orm:"row"`
}

func (Rand59V2) TableName() string { return "orm_rand_59" }

type Rand59V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 uuid.UUID                 `orm:"note"`
	F1 *int64                    `orm:"select,index=ri59_0_idx:desc,index=ri59_1_idx,index=ri59_3_idx"`
	F2 *orm.JSON[map[string]int] `orm:"size_"`
	F3 *int64                    `orm:"HOSP,index=ri59_3_idx"`
	F4 *uuid.UUID                `orm:"สถานะ,index=ri59_1_idx:desc"`
	F5 int64                     `orm:"group,index=ri59_2_idx:desc"`
	F6 float64                   `orm:"a1,default=1.5"`
	F7 *time.Time                `orm:"row"`
	F8 *orm.JSON[map[string]int] `orm:"Mixed"`
	F9 *int16                    `orm:"limit"`
}

func (Rand59V3) TableName() string { return "orm_rand_59" }

type Rand60V0 struct {
	ID int64
	F0 int64     `orm:"count"`
	F1 string    `orm:"Mixed,size=100,default='',comment=ชื่อ: ไทย,index=ri60_0_idx:desc"`
	F2 *orm.Date `orm:"from_date,index=ri60_0_idx"`
	F3 *string   `orm:"size_,size=50,comment='it''s, ok',index=ri60_0_idx"`
	F4 int32     `orm:"type_,default=7"`
}

func (Rand60V0) TableName() string { return "orm_rand_60" }

type Rand60V1 struct {
	ID int64
	F0 int64     `orm:"count"`
	F1 string    `orm:"Mixed,size=100,default='',comment=ชื่อ: ไทย,index=ri60_0_idx:desc,index=ri60_1_idx"`
	F2 *orm.Date `orm:"from_date,index=ri60_0_idx"`
	F3 *string   `orm:"size_,size=50,comment='it''s, ok',index=ri60_0_idx"`
	F4 int32     `orm:"type_,default=7"`
	F5 *bool     `orm:"group,comment='it''s, ok'"`
}

func (Rand60V1) TableName() string { return "orm_rand_60" }

type Rand60V2 struct {
	ID int64
	F0 int64     `orm:"count"`
	F1 string    `orm:"Mixed,size=100,default='',comment=ชื่อ: ไทย,index=ri60_0_idx:desc,index=ri60_1_idx"`
	F2 *orm.Date `orm:"from_date,index=ri60_0_idx"`
	F3 *string   `orm:"size_,size=50,comment='it''s, ok',index=ri60_0_idx"`
	F4 int32     `orm:"type_,default=7"`
	F5 *bool     `orm:"group,comment='it''s, ok'"`
	F6 bool      `orm:"values"`
	F7 float64   `orm:"limit,default=-0.25"`
	F8 *uint32   `orm:"ชื่อ_ไทย"`
}

func (Rand60V2) TableName() string { return "orm_rand_60" }

type Rand60V3 struct {
	ID  int64
	F0  int64                     `orm:"count"`
	F1  string                    `orm:"Mixed,size=100,default='',comment=ชื่อ: ไทย,index=ri60_0_idx:desc,index=ri60_1_idx"`
	F2  *orm.Date                 `orm:"from_date,index=ri60_0_idx"`
	F3  *string                   `orm:"size_,size=50,comment='it''s, ok',index=ri60_0_idx,index=ri60_3_idx"`
	F4  int32                     `orm:"type_,default=7"`
	F5  *bool                     `orm:"group,comment='it''s, ok',index=ri60_3_idx"`
	F6  bool                      `orm:"values"`
	F7  float64                   `orm:"limit,default=-0.25"`
	F8  *uint32                   `orm:"ชื่อ_ไทย"`
	F9  *orm.JSON[map[string]int] `orm:"desc"`
	F10 int16                     `orm:"user"`
	F11 float64                   `orm:"select"`
}

func (Rand60V3) TableName() string { return "orm_rand_60" }

type Rand61V0 struct {
	Ka string        `orm:"pk,size=10"`
	Kb int32         `orm:"pk"`
	F0 orm.TimeOfDay `orm:"rank"`
	F1 *uint32       `orm:"type_"`
	F2 time.Time     `orm:"check,index=ri61_0_idx"`
	F3 orm.TimeOfDay `orm:"สถานะ,index=ri61_0_idx"`
}

func (Rand61V0) TableName() string { return "orm_rand_61" }

type Rand61V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 orm.TimeOfDay             `orm:"rank,index=ri61_1_idx"`
	F1 *uint32                   `orm:"type_"`
	F2 time.Time                 `orm:"check,index=ri61_0_idx"`
	F3 orm.TimeOfDay             `orm:"สถานะ,index=ri61_0_idx"`
	F4 *orm.TimeOfDay            `orm:"primary,comment=ชื่อ: ไทย"`
	F5 *orm.JSON[map[string]int] `orm:"from_date"`
	F6 *time.Time                `orm:"desc,index=ri61_1_idx:desc"`
	F7 *orm.Date                 `orm:"HOSP"`
}

func (Rand61V1) TableName() string { return "orm_rand_61" }

type Rand61V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 orm.TimeOfDay             `orm:"rank,index=ri61_1_idx"`
	F1 *uint32                   `orm:"type_"`
	F2 time.Time                 `orm:"check,index=ri61_0_idx"`
	F3 orm.TimeOfDay             `orm:"สถานะ,index=ri61_0_idx,index=ri61_2_idx:desc"`
	F4 *orm.TimeOfDay            `orm:"primary,comment=ชื่อ: ไทย,index=ri61_2_idx"`
	F5 *orm.JSON[map[string]int] `orm:"from_date"`
	F6 *time.Time                `orm:"desc,index=ri61_1_idx:desc"`
	F7 *orm.Date                 `orm:"HOSP"`
	F8 float64                   `orm:"size_,default=1.5"`
	F9 int32                     `orm:"ชื่อ_ไทย"`
}

func (Rand61V2) TableName() string { return "orm_rand_61" }

type Rand61V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  orm.TimeOfDay             `orm:"rank,index=ri61_1_idx"`
	F1  *uint32                   `orm:"type_"`
	F2  time.Time                 `orm:"check,index=ri61_0_idx,index=ri61_3_idx:desc"`
	F3  orm.TimeOfDay             `orm:"สถานะ,index=ri61_0_idx,index=ri61_2_idx:desc"`
	F4  *orm.TimeOfDay            `orm:"primary,comment=ชื่อ: ไทย,index=ri61_2_idx"`
	F5  *orm.JSON[map[string]int] `orm:"from_date"`
	F6  *time.Time                `orm:"desc,index=ri61_1_idx:desc"`
	F7  *orm.Date                 `orm:"HOSP"`
	F8  float64                   `orm:"size_,default=1.5"`
	F9  int32                     `orm:"ชื่อ_ไทย,index=ri61_3_idx"`
	F10 *time.Time                `orm:"select,index=ri61_3_idx"`
}

func (Rand61V3) TableName() string { return "orm_rand_61" }

type Rand62V0 struct {
	ID uuid.UUID
	F0 float64 `orm:"key,default=-0.25"`
	F1 float64 `orm:"count,comment='it''s, ok'"`
}

func (Rand62V0) TableName() string { return "orm_rand order62" }

type Rand62V1 struct {
	ID uuid.UUID
	F0 float64   `orm:"key,default=-0.25"`
	F1 float64   `orm:"count,comment='it''s, ok'"`
	F2 bool      `orm:"size_,index=ri62_1_idx:desc"`
	F3 *orm.Date `orm:"type_,index=ri62_1_idx"`
	F4 string    `orm:"สถานะ,size=50,default='ไทย',index=ri62_1_idx"`
}

func (Rand62V1) TableName() string { return "orm_rand order62" }

type Rand62V2 struct {
	ID uuid.UUID
	F0 float64    `orm:"key,default=-0.25"`
	F1 float64    `orm:"count,comment='it''s, ok'"`
	F2 bool       `orm:"size_,index=ri62_1_idx:desc"`
	F3 *orm.Date  `orm:"type_,index=ri62_1_idx"`
	F4 string     `orm:"สถานะ,size=50,default='ไทย',index=ri62_1_idx"`
	F5 int32      `orm:"group,default=-5"`
	F6 bool       `orm:"order"`
	F7 *uuid.UUID `orm:"x"`
	F8 int16      `orm:"desc,comment=50% x; -- y"`
}

func (Rand62V2) TableName() string { return "orm_rand order62" }

type Rand62V3 struct {
	ID uuid.UUID
	F0 float64    `orm:"key,default=-0.25"`
	F1 float64    `orm:"count,comment='it''s, ok'"`
	F2 bool       `orm:"size_,index=ri62_1_idx:desc"`
	F3 *orm.Date  `orm:"type_,index=ri62_1_idx,index=ri62_3_idx:desc"`
	F4 string     `orm:"สถานะ,size=50,default='ไทย',index=ri62_1_idx"`
	F5 int32      `orm:"group,default=-5"`
	F6 bool       `orm:"order"`
	F7 *uuid.UUID `orm:"x"`
	F8 int16      `orm:"desc,comment=50% x; -- y"`
	F9 *uint32    `orm:"row"`
}

func (Rand62V3) TableName() string { return "orm_rand order62" }

type Rand63V0 struct {
	ID int64
	F0 int16 `orm:"x,index=ri63_0_idx"`
	F1 int16 `orm:"limit,index=ri63_0_idx:desc"`
	F2 bool  `orm:"select,comment=ชื่อ: ไทย"`
}

func (Rand63V0) TableName() string { return "orm_rand_63" }

type Rand63V1 struct {
	ID int64
	F0 int16          `orm:"x,index=ri63_0_idx"`
	F1 int16          `orm:"limit,index=ri63_0_idx:desc"`
	F2 bool           `orm:"select,comment=ชื่อ: ไทย"`
	F3 *time.Time     `orm:"name"`
	F4 *orm.TimeOfDay `orm:"primary"`
	F5 uint32         `orm:"rank"`
}

func (Rand63V1) TableName() string { return "orm_rand_63" }

type Rand63V2 struct {
	ID int64
	F0 int16                     `orm:"x,index=ri63_0_idx"`
	F1 int16                     `orm:"limit,index=ri63_0_idx:desc,index=ri63_2_idx"`
	F2 bool                      `orm:"select,comment=ชื่อ: ไทย"`
	F3 *time.Time                `orm:"name"`
	F4 *orm.TimeOfDay            `orm:"primary"`
	F5 uint32                    `orm:"rank,index=ri63_2_idx"`
	F6 *orm.JSON[map[string]int] `orm:"size_"`
	F7 *orm.JSON[map[string]int] `orm:"values,comment='a ? $1 @b'"`
	F8 int16                     `orm:"user"`
	F9 int16                     `orm:"Mixed,oneof=1 2 -3,default=2"`
}

func (Rand63V2) TableName() string { return "orm_rand_63" }

type Rand63V3 struct {
	ID  int64
	F0  int16                     `orm:"x,index=ri63_0_idx"`
	F1  int16                     `orm:"limit,index=ri63_0_idx:desc,index=ri63_2_idx"`
	F2  bool                      `orm:"select,comment=ชื่อ: ไทย"`
	F3  *time.Time                `orm:"name"`
	F4  *orm.TimeOfDay            `orm:"primary"`
	F5  uint32                    `orm:"rank,index=ri63_2_idx"`
	F6  *orm.JSON[map[string]int] `orm:"size_"`
	F7  *orm.JSON[map[string]int] `orm:"values,comment='a ? $1 @b'"`
	F8  int16                     `orm:"user"`
	F9  int16                     `orm:"Mixed,oneof=1 2 -3,default=2"`
	F10 *orm.JSON[map[string]int] `orm:"group"`
}

func (Rand63V3) TableName() string { return "orm_rand_63" }

type Rand64V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 uuid.UUID `orm:"HOSP,index=ri64_0_idx"`
	F1 string    `orm:"default_,size=50,comment=ชื่อ: ไทย"`
	F2 int64     `orm:"size_,comment='a ? $1 @b',index=ri64_0_idx:desc"`
	F3 *float64  `orm:"user,default=1.5"`
}

func (Rand64V0) TableName() string { return "orm_rand_64" }

type Rand64V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 uuid.UUID  `orm:"HOSP,index=ri64_0_idx"`
	F1 string     `orm:"default_,size=50,comment=ชื่อ: ไทย"`
	F2 int64      `orm:"size_,comment='a ? $1 @b',index=ri64_0_idx:desc,index=ri64_1_idx:desc"`
	F3 *float64   `orm:"user,default=1.5"`
	F4 *time.Time `orm:"count"`
	F5 string     `orm:"from_date,size=50,oneof='ก' 'ข ค',default='ก',index=ri64_1_idx:desc"`
	F6 *orm.Date  `orm:"ชื่อ_ไทย"`
}

func (Rand64V1) TableName() string { return "orm_rand_64" }

type Rand64V2 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 uuid.UUID      `orm:"HOSP,index=ri64_0_idx"`
	F1 string         `orm:"default_,size=50,comment=ชื่อ: ไทย,index=ri64_2_idx"`
	F2 int64          `orm:"size_,comment='a ? $1 @b',index=ri64_0_idx:desc,index=ri64_1_idx:desc"`
	F3 *float64       `orm:"user,default=1.5"`
	F4 *time.Time     `orm:"count"`
	F5 string         `orm:"from_date,size=50,oneof='ก' 'ข ค',default='ก',index=ri64_1_idx:desc"`
	F6 *orm.Date      `orm:"ชื่อ_ไทย"`
	F7 *string        `orm:"group,size=20,index=ri64_2_idx:desc"`
	F8 *orm.Date      `orm:"limit"`
	F9 *orm.TimeOfDay `orm:"order"`
}

func (Rand64V2) TableName() string { return "orm_rand_64" }

type Rand64V3 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  uuid.UUID      `orm:"HOSP,index=ri64_0_idx"`
	F1  string         `orm:"default_,size=50,comment=ชื่อ: ไทย,index=ri64_2_idx"`
	F2  int64          `orm:"size_,comment='a ? $1 @b',index=ri64_0_idx:desc,index=ri64_1_idx:desc"`
	F3  *float64       `orm:"user,default=1.5"`
	F4  *time.Time     `orm:"count"`
	F5  string         `orm:"from_date,size=50,oneof='ก' 'ข ค',default='ก',index=ri64_1_idx:desc"`
	F6  *orm.Date      `orm:"ชื่อ_ไทย,index=ri64_3_idx:desc"`
	F7  *string        `orm:"group,size=20,index=ri64_2_idx:desc"`
	F8  *orm.Date      `orm:"limit"`
	F9  *orm.TimeOfDay `orm:"order"`
	F10 *int64         `orm:"rank,index=ri64_3_idx"`
	F11 int64          `orm:"check"`
	F12 uint32         `orm:"key"`
	F13 *orm.Date      `orm:"Mixed"`
}

func (Rand64V3) TableName() string { return "orm_rand_64" }

type Rand65V0 struct {
	ID int64
	F0 *time.Time `orm:"HOSP,index=ri65_0_idx:desc"`
	F1 int32      `orm:"a1,index=ri65_0_idx"`
	F2 []byte     `orm:"order"`
}

func (Rand65V0) TableName() string { return "orm_rand_65" }

type Rand65V1 struct {
	ID int64
	F0 *time.Time `orm:"HOSP,index=ri65_0_idx:desc"`
	F1 int32      `orm:"a1,index=ri65_0_idx,index=ri65_1_idx"`
	F2 []byte     `orm:"order"`
	F3 *time.Time `orm:"size_"`
	F4 *int16     `orm:"note,index=ri65_1_idx"`
	F5 *time.Time `orm:"limit"`
	F6 *orm.Date  `db:"index" orm:"comment=50% x; -- y"`
}

func (Rand65V1) TableName() string { return "orm_rand_65" }

type Rand65V2 struct {
	ID  int64
	F0  *time.Time `orm:"HOSP,index=ri65_0_idx:desc,index=ri65_2_idx:desc"`
	F1  int32      `orm:"a1,index=ri65_0_idx,index=ri65_1_idx"`
	F2  []byte     `orm:"order"`
	F3  *time.Time `orm:"size_,index=ri65_2_idx:desc"`
	F4  *int16     `orm:"note,index=ri65_1_idx,index=ri65_2_idx"`
	F5  *time.Time `orm:"limit"`
	F6  *orm.Date  `db:"index" orm:"comment=50% x; -- y"`
	F7  int32      `orm:"values,default=-5"`
	F8  string     `orm:"rank,enum='a' 'b',default='a'"`
	F9  float64    `orm:"key,comment=50% x; -- y"`
	F10 *bool      `orm:"count,default=false"`
}

func (Rand65V2) TableName() string { return "orm_rand_65" }

type Rand65V3 struct {
	ID  int64
	F0  *time.Time `orm:"HOSP,index=ri65_0_idx:desc,index=ri65_2_idx:desc"`
	F1  int32      `orm:"a1,index=ri65_0_idx,index=ri65_1_idx"`
	F2  []byte     `orm:"order"`
	F3  *time.Time `orm:"size_,index=ri65_2_idx:desc"`
	F4  *int16     `orm:"note,index=ri65_1_idx,index=ri65_2_idx"`
	F5  *time.Time `orm:"limit"`
	F6  *orm.Date  `db:"index" orm:"comment=50% x; -- y"`
	F7  int32      `orm:"values,default=-5"`
	F8  string     `orm:"rank,enum='a' 'b',default='a'"`
	F9  float64    `orm:"key,comment=50% x; -- y"`
	F10 *bool      `orm:"count,default=false"`
	F11 *uuid.UUID `orm:"primary,comment='it''s, ok',unique=ri65_3_idx"`
	F12 *orm.Date  `orm:"default_"`
	F13 uint32     `orm:"name"`
}

func (Rand65V3) TableName() string { return "orm_rand_65" }

type Rand66V0 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"row"`
	F1 uuid.UUID                 `orm:"default_,comment='it''s, ok'"`
}

func (Rand66V0) TableName() string { return "orm_rand_66" }

type Rand66V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"row"`
	F1 uuid.UUID                 `orm:"default_,comment='it''s, ok',index=ri66_1_idx"`
	F2 *time.Time                `orm:"select,index=ri66_1_idx:desc"`
	F3 *uuid.UUID                `orm:"primary"`
}

func (Rand66V1) TableName() string { return "orm_rand_66" }

type Rand66V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"row"`
	F1 uuid.UUID                 `orm:"default_,comment='it''s, ok',index=ri66_1_idx"`
	F2 *time.Time                `orm:"select,index=ri66_1_idx:desc"`
	F3 *uuid.UUID                `orm:"primary"`
	F4 *time.Time                `orm:"values"`
	F5 *float64                  `orm:"count,default=-0.25"`
}

func (Rand66V2) TableName() string { return "orm_rand_66" }

type Rand66V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 *orm.JSON[map[string]int] `orm:"row"`
	F1 uuid.UUID                 `orm:"default_,comment='it''s, ok',index=ri66_1_idx"`
	F2 *time.Time                `orm:"select,index=ri66_1_idx:desc,index=ri66_3_idx"`
	F3 *uuid.UUID                `orm:"primary,index=ri66_3_idx:desc"`
	F4 *time.Time                `orm:"values"`
	F5 *float64                  `orm:"count,default=-0.25"`
	F6 string                    `orm:"ชื่อ_ไทย,size=50,comment='a ? $1 @b'"`
	F7 int16                     `orm:"desc"`
}

func (Rand66V3) TableName() string { return "orm_rand_66" }

type Rand67V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 float64 `orm:"limit"`
	F1 int16   `orm:"x,oneof=1 2 -3,default=2"`
	F2 int16   `orm:"row"`
	F3 *int32  `orm:"select"`
	F4 uint32  `orm:"HOSP,index=ri67_0_idx:desc"`
}

func (Rand67V0) TableName() string { return "orm_rand_67" }

type Rand67V1 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 float64  `orm:"limit"`
	F1 int16    `orm:"x,oneof=1 2 -3,default=2,index=ri67_1_idx"`
	F2 int16    `orm:"row,index=ri67_1_idx:desc"`
	F3 *int32   `orm:"select"`
	F4 uint32   `orm:"HOSP,index=ri67_0_idx:desc,index=ri67_1_idx"`
	F5 int32    `orm:"desc,default=-5"`
	F6 *float64 `orm:"note"`
}

func (Rand67V1) TableName() string { return "orm_rand_67" }

type Rand67V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 float64    `orm:"limit"`
	F1 int16      `orm:"x,oneof=1 2 -3,default=2,index=ri67_1_idx,index=ri67_2_idx"`
	F2 int16      `orm:"row,index=ri67_1_idx:desc,index=ri67_2_idx"`
	F3 *int32     `orm:"select"`
	F4 uint32     `orm:"HOSP,index=ri67_0_idx:desc,index=ri67_1_idx,index=ri67_2_idx"`
	F5 int32      `orm:"desc,default=-5"`
	F6 *float64   `orm:"note"`
	F7 *time.Time `orm:"order,comment=ชื่อ: ไทย"`
	F8 *uuid.UUID `orm:"values"`
}

func (Rand67V2) TableName() string { return "orm_rand_67" }

type Rand67V3 struct {
	Ka  string     `orm:"pk,size=10"`
	Kb  int32      `orm:"pk"`
	F0  float64    `orm:"limit"`
	F1  int16      `orm:"x,oneof=1 2 -3,default=2,index=ri67_1_idx,index=ri67_2_idx,index=ri67_3_idx"`
	F2  int16      `orm:"row,index=ri67_1_idx:desc,index=ri67_2_idx"`
	F3  *int32     `orm:"select"`
	F4  uint32     `orm:"HOSP,index=ri67_0_idx:desc,index=ri67_1_idx,index=ri67_2_idx"`
	F5  int32      `orm:"desc,default=-5"`
	F6  *float64   `orm:"note"`
	F7  *time.Time `orm:"order,comment=ชื่อ: ไทย"`
	F8  *uuid.UUID `orm:"values"`
	F9  *orm.Date  `orm:"check"`
	F10 int16      `orm:"a1,oneof=1 2 -3,default=2"`
	F11 *int16     `orm:"user"`
}

func (Rand67V3) TableName() string { return "orm_rand_67" }

type Rand68V0 struct {
	ID uuid.UUID
	F0 time.Time `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri68_0_idx"`
	F1 []byte    `orm:"count,comment='a ? $1 @b'"`
}

func (Rand68V0) TableName() string { return "orm_rand_68" }

type Rand68V1 struct {
	ID uuid.UUID
	F0 time.Time `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri68_0_idx"`
	F1 []byte    `orm:"count,comment='a ? $1 @b'"`
	F2 bool      `orm:"note,comment=50% x; -- y"`
	F3 int16     `orm:"key"`
	F4 int16     `orm:"name"`
	F5 uint32    `orm:"rank"`
}

func (Rand68V1) TableName() string { return "orm_rand_68" }

type Rand68V2 struct {
	ID uuid.UUID
	F0 time.Time                 `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri68_0_idx,index=ri68_2_idx:desc"`
	F1 []byte                    `orm:"count,comment='a ? $1 @b'"`
	F2 bool                      `orm:"note,comment=50% x; -- y,index=ri68_2_idx"`
	F3 int16                     `orm:"key"`
	F4 int16                     `orm:"name"`
	F5 uint32                    `orm:"rank,index=ri68_2_idx"`
	F6 *bool                     `orm:"check,default=true,comment=ชื่อ: ไทย"`
	F7 *orm.JSON[map[string]int] `orm:"desc"`
	F8 *time.Time                `orm:"Mixed,comment=50% x; -- y"`
}

func (Rand68V2) TableName() string { return "orm_rand_68" }

type Rand68V3 struct {
	ID  uuid.UUID
	F0  time.Time                 `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri68_0_idx,index=ri68_2_idx:desc"`
	F1  []byte                    `orm:"count,comment='a ? $1 @b'"`
	F2  bool                      `orm:"note,comment=50% x; -- y,index=ri68_2_idx"`
	F3  int16                     `orm:"key"`
	F4  int16                     `orm:"name"`
	F5  uint32                    `orm:"rank,index=ri68_2_idx"`
	F6  *bool                     `orm:"check,default=true,comment=ชื่อ: ไทย,index=ri68_3_idx:desc"`
	F7  *orm.JSON[map[string]int] `orm:"desc"`
	F8  *time.Time                `orm:"Mixed,comment=50% x; -- y,index=ri68_3_idx:desc"`
	F9  int64                     `orm:"HOSP"`
	F10 uint32                    `orm:"group"`
	F11 *float64                  `orm:"x"`
	F12 string                    `orm:"row,size=50,comment=50% x; -- y"`
}

func (Rand68V3) TableName() string { return "orm_rand_68" }

type Rand69V0 struct {
	ID uuid.UUID
	F0 *uuid.UUID               `orm:"values,index=ri69_0_idx"`
	F1 orm.JSON[map[string]int] `orm:"user"`
	F2 *int64                   `db:"index" orm:"index=ri69_0_idx"`
	F3 uint32                   `orm:"name,index=ri69_0_idx"`
}

func (Rand69V0) TableName() string { return "orm_rand_69" }

type Rand69V1 struct {
	ID uuid.UUID
	F0 *uuid.UUID                `orm:"values,index=ri69_0_idx"`
	F1 orm.JSON[map[string]int]  `orm:"user"`
	F2 *int64                    `db:"index" orm:"index=ri69_0_idx"`
	F3 uint32                    `orm:"name,index=ri69_0_idx"`
	F4 uint32                    `orm:"x"`
	F5 int32                     `orm:"from_date,default=0"`
	F6 *orm.JSON[map[string]int] `orm:"row"`
	F7 *int16                    `orm:"group,oneof=1 2 -3,default=2"`
}

func (Rand69V1) TableName() string { return "orm_rand_69" }

type Rand69V2 struct {
	ID  uuid.UUID
	F0  *uuid.UUID                `orm:"values,index=ri69_0_idx"`
	F1  orm.JSON[map[string]int]  `orm:"user"`
	F2  *int64                    `db:"index" orm:"index=ri69_0_idx"`
	F3  uint32                    `orm:"name,index=ri69_0_idx"`
	F4  uint32                    `orm:"x"`
	F5  int32                     `orm:"from_date,default=0"`
	F6  *orm.JSON[map[string]int] `orm:"row"`
	F7  *int16                    `orm:"group,oneof=1 2 -3,default=2"`
	F8  *orm.JSON[map[string]int] `orm:"สถานะ"`
	F9  int16                     `orm:"Mixed,oneof=1 2 -3,default=2"`
	F10 *orm.TimeOfDay            `orm:"primary"`
}

func (Rand69V2) TableName() string { return "orm_rand_69" }

type Rand69V3 struct {
	ID  uuid.UUID
	F0  *uuid.UUID                `orm:"values,index=ri69_0_idx"`
	F1  orm.JSON[map[string]int]  `orm:"user"`
	F2  *int64                    `db:"index" orm:"index=ri69_0_idx,index=ri69_3_idx"`
	F3  uint32                    `orm:"name,index=ri69_0_idx"`
	F4  uint32                    `orm:"x"`
	F5  int32                     `orm:"from_date,default=0,index=ri69_3_idx:desc"`
	F6  *orm.JSON[map[string]int] `orm:"row"`
	F7  *int16                    `orm:"group,oneof=1 2 -3,default=2"`
	F8  *orm.JSON[map[string]int] `orm:"สถานะ"`
	F9  int16                     `orm:"Mixed,oneof=1 2 -3,default=2"`
	F10 *orm.TimeOfDay            `orm:"primary"`
	F11 int32                     `orm:"key,default=-5"`
}

func (Rand69V3) TableName() string { return "orm_rand_69" }

type Rand70V0 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 int16                    `orm:"primary,default=-5,index=ri70_0_idx"`
	F2 time.Time                `orm:"rank,comment=ชื่อ: ไทย,index=ri70_0_idx"`
	F3 *int64                   `orm:"HOSP,comment='it''s, ok'"`
	F4 orm.JSON[map[string]int] `orm:"Mixed"`
}

func (Rand70V0) TableName() string { return "orm_rand_ตาราง70" }

type Rand70V1 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 int16                    `orm:"primary,default=-5,index=ri70_0_idx,index=ri70_1_idx:desc"`
	F2 time.Time                `orm:"rank,comment=ชื่อ: ไทย,index=ri70_0_idx"`
	F3 *int64                   `orm:"HOSP,comment='it''s, ok'"`
	F4 orm.JSON[map[string]int] `orm:"Mixed"`
	F5 *float64                 `orm:"size_,default=1.5,comment=50% x; -- y"`
	F6 *time.Time               `orm:"x"`
}

func (Rand70V1) TableName() string { return "orm_rand_ตาราง70" }

type Rand70V2 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 int16                    `orm:"primary,default=-5,index=ri70_0_idx,index=ri70_1_idx:desc"`
	F2 time.Time                `orm:"rank,comment=ชื่อ: ไทย,index=ri70_0_idx"`
	F3 *int64                   `orm:"HOSP,comment='it''s, ok'"`
	F4 orm.JSON[map[string]int] `orm:"Mixed"`
	F5 *float64                 `orm:"size_,default=1.5,comment=50% x; -- y"`
	F6 *time.Time               `orm:"x"`
	F7 *time.Time               `orm:"a1,unique=ri70_2_idx"`
}

func (Rand70V2) TableName() string { return "orm_rand_ตาราง70" }

type Rand70V3 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 int16                    `orm:"primary,default=-5,index=ri70_0_idx,index=ri70_1_idx:desc"`
	F2 time.Time                `orm:"rank,comment=ชื่อ: ไทย,index=ri70_0_idx"`
	F3 *int64                   `orm:"HOSP,comment='it''s, ok'"`
	F4 orm.JSON[map[string]int] `orm:"Mixed"`
	F5 *float64                 `orm:"size_,default=1.5,comment=50% x; -- y"`
	F6 *time.Time               `orm:"x"`
	F7 *time.Time               `orm:"a1,unique=ri70_2_idx,index=ri70_3_idx:desc"`
	F8 *int64                   `orm:"type_,index=ri70_3_idx:desc"`
}

func (Rand70V3) TableName() string { return "orm_rand_ตาราง70" }

type Rand71V0 struct {
	ID uuid.UUID
	F0 int32                    `orm:"row,comment='a ? $1 @b'"`
	F1 time.Time                `db:"index" orm:"index=ri71_0_idx"`
	F2 orm.JSON[map[string]int] `orm:"name"`
	F3 uuid.UUID                `orm:"desc"`
	F4 uuid.UUID                `orm:"สถานะ"`
}

func (Rand71V0) TableName() string { return "orm_rand_71" }

type Rand71V1 struct {
	ID uuid.UUID
	F0 int32                    `orm:"row,comment='a ? $1 @b',index=ri71_1_idx"`
	F1 time.Time                `db:"index" orm:"index=ri71_0_idx,index=ri71_1_idx"`
	F2 orm.JSON[map[string]int] `orm:"name"`
	F3 uuid.UUID                `orm:"desc"`
	F4 uuid.UUID                `orm:"สถานะ"`
	F5 float64                  `orm:"ชื่อ_ไทย,default=-0.25,comment='it''s, ok'"`
}

func (Rand71V1) TableName() string { return "orm_rand_71" }

type Rand71V2 struct {
	ID uuid.UUID
	F0 int32                    `orm:"row,comment='a ? $1 @b',index=ri71_1_idx"`
	F1 time.Time                `db:"index" orm:"index=ri71_0_idx,index=ri71_1_idx"`
	F2 orm.JSON[map[string]int] `orm:"name"`
	F3 uuid.UUID                `orm:"desc"`
	F4 uuid.UUID                `orm:"สถานะ,index=ri71_2_idx"`
	F5 float64                  `orm:"ชื่อ_ไทย,default=-0.25,comment='it''s, ok'"`
	F6 *orm.Date                `orm:"from_date,comment='a ? $1 @b'"`
}

func (Rand71V2) TableName() string { return "orm_rand_71" }

type Rand71V3 struct {
	ID  uuid.UUID
	F0  int32                    `orm:"row,comment='a ? $1 @b',index=ri71_1_idx"`
	F1  time.Time                `db:"index" orm:"index=ri71_0_idx,index=ri71_1_idx"`
	F2  orm.JSON[map[string]int] `orm:"name"`
	F3  uuid.UUID                `orm:"desc"`
	F4  uuid.UUID                `orm:"สถานะ,index=ri71_2_idx"`
	F5  float64                  `orm:"ชื่อ_ไทย,default=-0.25,comment='it''s, ok'"`
	F6  *orm.Date                `orm:"from_date,comment='a ? $1 @b'"`
	F7  int16                    `orm:"user,oneof=1 2 -3,default=2"`
	F8  string                   `orm:"Mixed,size=50,comment=50% x; -- y,index=ri71_3_idx"`
	F9  int16                    `orm:"note,default=-5"`
	F10 *orm.TimeOfDay           `orm:"HOSP,comment='a ? $1 @b'"`
}

func (Rand71V3) TableName() string { return "orm_rand_71" }

type Rand72V0 struct {
	ID uuid.UUID
	F0 uint32    `orm:"from_date"`
	F1 orm.Date  `orm:"primary,comment='it''s, ok',index=ri72_0_idx"`
	F2 uuid.UUID `orm:"HOSP,index=ri72_0_idx"`
	F3 int32     `orm:"สถานะ,oneof=1 2 -3,default=2"`
}

func (Rand72V0) TableName() string { return "orm_rand_72" }

type Rand72V1 struct {
	ID uuid.UUID
	F0 uint32     `orm:"from_date,index=ri72_1_idx"`
	F1 orm.Date   `orm:"primary,comment='it''s, ok',index=ri72_0_idx"`
	F2 uuid.UUID  `orm:"HOSP,index=ri72_0_idx"`
	F3 int32      `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F4 *time.Time `orm:"ชื่อ_ไทย,index=ri72_1_idx"`
	F5 float64    `orm:"x"`
	F6 *time.Time `orm:"select"`
	F7 *orm.Date  `orm:"user,comment=50% x; -- y"`
}

func (Rand72V1) TableName() string { return "orm_rand_72" }

type Rand72V2 struct {
	ID  uuid.UUID
	F0  uint32         `orm:"from_date,index=ri72_1_idx,index=ri72_2_idx"`
	F1  orm.Date       `orm:"primary,comment='it''s, ok',index=ri72_0_idx"`
	F2  uuid.UUID      `orm:"HOSP,index=ri72_0_idx"`
	F3  int32          `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F4  *time.Time     `orm:"ชื่อ_ไทย,index=ri72_1_idx,index=ri72_2_idx:desc"`
	F5  float64        `orm:"x"`
	F6  *time.Time     `orm:"select"`
	F7  *orm.Date      `orm:"user,comment=50% x; -- y,index=ri72_2_idx"`
	F8  *string        `orm:"type_,size=50,oneof='a' 'b',default='a'"`
	F9  *orm.TimeOfDay `orm:"desc"`
	F10 uint32         `orm:"a1,comment=50% x; -- y"`
}

func (Rand72V2) TableName() string { return "orm_rand_72" }

type Rand72V3 struct {
	ID  uuid.UUID
	F0  uint32         `orm:"from_date,index=ri72_1_idx,index=ri72_2_idx"`
	F1  orm.Date       `orm:"primary,comment='it''s, ok',index=ri72_0_idx"`
	F2  uuid.UUID      `orm:"HOSP,index=ri72_0_idx"`
	F3  int32          `orm:"สถานะ,oneof=1 2 -3,default=2"`
	F4  *time.Time     `orm:"ชื่อ_ไทย,index=ri72_1_idx,index=ri72_2_idx:desc,index=ri72_3_idx"`
	F5  float64        `orm:"x"`
	F6  *time.Time     `orm:"select,index=ri72_3_idx"`
	F7  *orm.Date      `orm:"user,comment=50% x; -- y,index=ri72_2_idx"`
	F8  *string        `orm:"type_,size=50,oneof='a' 'b',default='a'"`
	F9  *orm.TimeOfDay `orm:"desc"`
	F10 uint32         `orm:"a1,comment=50% x; -- y"`
	F11 bool           `orm:"rank,index=ri72_3_idx"`
}

func (Rand72V3) TableName() string { return "orm_rand_72" }

type Rand73V0 struct {
	ID int64
	F0 uint32        `orm:"desc,index=ri73_0_idx:desc"`
	F1 float64       `orm:"count"`
	F2 orm.TimeOfDay `orm:"primary"`
	F3 bool          `orm:"x"`
}

func (Rand73V0) TableName() string { return "orm_rand_73" }

type Rand73V1 struct {
	ID int64
	F0 uint32        `orm:"desc,index=ri73_0_idx:desc"`
	F1 float64       `orm:"count"`
	F2 orm.TimeOfDay `orm:"primary"`
	F3 bool          `orm:"x"`
	F4 float64       `orm:"from_date,default=-0.25"`
	F5 *string       `orm:"values,size=100"`
	F6 *int64        `orm:"type_"`
}

func (Rand73V1) TableName() string { return "orm_rand_73" }

type Rand73V2 struct {
	ID int64
	F0 uint32        `orm:"desc,index=ri73_0_idx:desc"`
	F1 float64       `orm:"count"`
	F2 orm.TimeOfDay `orm:"primary"`
	F3 bool          `orm:"x"`
	F4 float64       `orm:"from_date,default=-0.25"`
	F5 *string       `orm:"values,size=100"`
	F6 *int64        `orm:"type_"`
	F7 int16         `orm:"user,comment=ชื่อ: ไทย"`
	F8 int16         `orm:"a1"`
}

func (Rand73V2) TableName() string { return "orm_rand_73" }

type Rand73V3 struct {
	ID  int64
	F0  uint32        `orm:"desc,index=ri73_0_idx:desc"`
	F1  float64       `orm:"count"`
	F2  orm.TimeOfDay `orm:"primary"`
	F3  bool          `orm:"x"`
	F4  float64       `orm:"from_date,default=-0.25"`
	F5  *string       `orm:"values,size=100"`
	F6  *int64        `orm:"type_"`
	F7  int16         `orm:"user,comment=ชื่อ: ไทย"`
	F8  int16         `orm:"a1"`
	F9  *int64        `orm:"rank,comment='a ? $1 @b'"`
	F10 int64         `orm:"check"`
	F11 *time.Time    `orm:"note"`
}

func (Rand73V3) TableName() string { return "orm_rand_73" }

type Rand74V0 struct {
	ID int64
	F0 int16          `orm:"a1,index=ri74_0_idx"`
	F1 int16          `orm:"from_date"`
	F2 int16          `orm:"Mixed,default=0"`
	F3 *orm.TimeOfDay `orm:"order,index=ri74_0_idx"`
	F4 *int64         `orm:"select,index=ri74_0_idx"`
}

func (Rand74V0) TableName() string { return "orm_rand_74" }

type Rand74V1 struct {
	ID int64
	F0 int16          `orm:"a1,index=ri74_0_idx"`
	F1 int16          `orm:"from_date"`
	F2 int16          `orm:"Mixed,default=0"`
	F3 *orm.TimeOfDay `orm:"order,index=ri74_0_idx,index=ri74_1_idx"`
	F4 *int64         `orm:"select,index=ri74_0_idx"`
	F5 *orm.Date      `orm:"type_,index=ri74_1_idx:desc"`
	F6 *orm.TimeOfDay `orm:"size_"`
	F7 *uuid.UUID     `orm:"note"`
	F8 *bool          `orm:"ชื่อ_ไทย,default=false"`
}

func (Rand74V1) TableName() string { return "orm_rand_74" }

type Rand74V2 struct {
	ID  int64
	F0  int16          `orm:"a1,index=ri74_0_idx"`
	F1  int16          `orm:"from_date"`
	F2  int16          `orm:"Mixed,default=0"`
	F3  *orm.TimeOfDay `orm:"order,index=ri74_0_idx,index=ri74_1_idx"`
	F4  *int64         `orm:"select,index=ri74_0_idx"`
	F5  *orm.Date      `orm:"type_,index=ri74_1_idx:desc,index=ri74_2_idx:desc"`
	F6  *orm.TimeOfDay `orm:"size_"`
	F7  *uuid.UUID     `orm:"note,index=ri74_2_idx:desc"`
	F8  *bool          `orm:"ชื่อ_ไทย,default=false"`
	F9  *float64       `orm:"count"`
	F10 *int32         `orm:"limit,default=7,index=ri74_2_idx"`
	F11 *orm.Date      `db:"index" orm:"comment='a ? $1 @b'"`
}

func (Rand74V2) TableName() string { return "orm_rand_74" }

type Rand74V3 struct {
	ID  int64
	F0  int16          `orm:"a1,index=ri74_0_idx,index=ri74_3_idx"`
	F1  int16          `orm:"from_date"`
	F2  int16          `orm:"Mixed,default=0,index=ri74_3_idx:desc"`
	F3  *orm.TimeOfDay `orm:"order,index=ri74_0_idx,index=ri74_1_idx"`
	F4  *int64         `orm:"select,index=ri74_0_idx"`
	F5  *orm.Date      `orm:"type_,index=ri74_1_idx:desc,index=ri74_2_idx:desc"`
	F6  *orm.TimeOfDay `orm:"size_"`
	F7  *uuid.UUID     `orm:"note,index=ri74_2_idx:desc"`
	F8  *bool          `orm:"ชื่อ_ไทย,default=false"`
	F9  *float64       `orm:"count"`
	F10 *int32         `orm:"limit,default=7,index=ri74_2_idx,index=ri74_3_idx"`
	F11 *orm.Date      `db:"index" orm:"comment='a ? $1 @b'"`
	F12 *string        `orm:"สถานะ,size=50"`
	F13 *orm.Date      `orm:"desc"`
}

func (Rand74V3) TableName() string { return "orm_rand_74" }

type Rand75V0 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 *bool                    `orm:"type_,comment='it''s, ok',index=ri75_0_idx:desc"`
	F1 float64                  `orm:"primary"`
	F2 bool                     `orm:"check,default=false,comment=ชื่อ: ไทย"`
	F3 orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F4 uint32                   `orm:"select,index=ri75_0_idx:desc"`
}

func (Rand75V0) TableName() string { return "orm_rand_75" }

type Rand75V1 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 *bool                    `orm:"type_,comment='it''s, ok',index=ri75_0_idx:desc,index=ri75_1_idx"`
	F1 float64                  `orm:"primary"`
	F2 bool                     `orm:"check,default=false,comment=ชื่อ: ไทย"`
	F3 orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F4 uint32                   `orm:"select,index=ri75_0_idx:desc"`
	F5 *orm.TimeOfDay           `orm:"note,index=ri75_1_idx"`
}

func (Rand75V1) TableName() string { return "orm_rand_75" }

type Rand75V2 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 *bool                    `orm:"type_,comment='it''s, ok',index=ri75_0_idx:desc,index=ri75_1_idx"`
	F1 float64                  `orm:"primary"`
	F2 bool                     `orm:"check,default=false,comment=ชื่อ: ไทย"`
	F3 orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F4 uint32                   `orm:"select,index=ri75_0_idx:desc"`
	F5 *orm.TimeOfDay           `orm:"note,index=ri75_1_idx"`
	F6 int16                    `orm:"name,default=-5"`
	F7 int64                    `orm:"from_date"`
}

func (Rand75V2) TableName() string { return "orm_rand_75" }

type Rand75V3 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 *bool                    `orm:"type_,comment='it''s, ok',index=ri75_0_idx:desc,index=ri75_1_idx"`
	F1 float64                  `orm:"primary"`
	F2 bool                     `orm:"check,default=false,comment=ชื่อ: ไทย"`
	F3 orm.JSON[map[string]int] `orm:"count,comment=ชื่อ: ไทย"`
	F4 uint32                   `orm:"select,index=ri75_0_idx:desc,index=ri75_3_idx"`
	F5 *orm.TimeOfDay           `orm:"note,index=ri75_1_idx"`
	F6 int16                    `orm:"name,default=-5"`
	F7 int64                    `orm:"from_date"`
	F8 *uuid.UUID               `orm:"size_,comment='a ? $1 @b'"`
}

func (Rand75V3) TableName() string { return "orm_rand_75" }

type Rand76V0 struct {
	ID int64
	F0 []byte                   `orm:"HOSP"`
	F1 orm.JSON[map[string]int] `orm:"default_,comment=ชื่อ: ไทย"`
	F2 orm.Date                 `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F3 bool                     `orm:"row,comment=50% x; -- y"`
	F4 bool                     `orm:"type_,index=ri76_0_idx:desc"`
}

func (Rand76V0) TableName() string { return "orm_rand_Mixed76" }

type Rand76V1 struct {
	ID int64
	F0 []byte                   `orm:"HOSP"`
	F1 orm.JSON[map[string]int] `orm:"default_,comment=ชื่อ: ไทย"`
	F2 orm.Date                 `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri76_1_idx"`
	F3 bool                     `orm:"row,comment=50% x; -- y"`
	F4 bool                     `orm:"type_,index=ri76_0_idx:desc,index=ri76_1_idx:desc"`
	F5 *uint32                  `orm:"select,index=ri76_1_idx:desc"`
	F6 float64                  `orm:"key"`
}

func (Rand76V1) TableName() string { return "orm_rand_Mixed76" }

type Rand76V2 struct {
	ID int64
	F0 []byte                   `orm:"HOSP"`
	F1 orm.JSON[map[string]int] `orm:"default_,comment=ชื่อ: ไทย"`
	F2 orm.Date                 `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri76_1_idx"`
	F3 bool                     `orm:"row,comment=50% x; -- y"`
	F4 bool                     `orm:"type_,index=ri76_0_idx:desc,index=ri76_1_idx:desc,index=ri76_2_idx:desc"`
	F5 *uint32                  `orm:"select,index=ri76_1_idx:desc"`
	F6 float64                  `orm:"key"`
	F7 *int64                   `orm:"user"`
	F8 int64                    `orm:"check"`
}

func (Rand76V2) TableName() string { return "orm_rand_Mixed76" }

type Rand76V3 struct {
	ID  int64
	F0  []byte                   `orm:"HOSP"`
	F1  orm.JSON[map[string]int] `orm:"default_,comment=ชื่อ: ไทย"`
	F2  orm.Date                 `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri76_1_idx"`
	F3  bool                     `orm:"row,comment=50% x; -- y"`
	F4  bool                     `orm:"type_,index=ri76_0_idx:desc,index=ri76_1_idx:desc,index=ri76_2_idx:desc,index=ri76_3_idx:desc"`
	F5  *uint32                  `orm:"select,index=ri76_1_idx:desc"`
	F6  float64                  `orm:"key"`
	F7  *int64                   `orm:"user"`
	F8  int64                    `orm:"check"`
	F9  string                   `orm:"group,size=50"`
	F10 *time.Time               `orm:"desc,index=ri76_3_idx"`
}

func (Rand76V3) TableName() string { return "orm_rand_Mixed76" }

type Rand77V0 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 []byte                   `orm:"group,comment=50% x; -- y"`
	F2 uint32                   `orm:"row"`
}

func (Rand77V0) TableName() string { return "orm_rand_77" }

type Rand77V1 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 []byte                   `orm:"group,comment=50% x; -- y"`
	F2 uint32                   `orm:"row"`
	F3 *string                  `orm:"user,size=100,oneof='it''s' 'x,y',default='it''s'"`
	F4 string                   `orm:"primary,size=20,default='x'"`
	F5 *orm.TimeOfDay           `orm:"HOSP"`
}

func (Rand77V1) TableName() string { return "orm_rand_77" }

type Rand77V2 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 []byte                   `orm:"group,comment=50% x; -- y"`
	F2 uint32                   `orm:"row"`
	F3 *string                  `orm:"user,size=100,oneof='it''s' 'x,y',default='it''s'"`
	F4 string                   `orm:"primary,size=20,default='x',index=ri77_2_idx:desc"`
	F5 *orm.TimeOfDay           `orm:"HOSP,index=ri77_2_idx:desc"`
	F6 *orm.TimeOfDay           `orm:"count,index=ri77_2_idx"`
	F7 uint32                   `orm:"select"`
	F8 *int16                   `orm:"name"`
}

func (Rand77V2) TableName() string { return "orm_rand_77" }

type Rand77V3 struct {
	ID int64
	F0 orm.JSON[map[string]int] `orm:"values"`
	F1 []byte                   `orm:"group,comment=50% x; -- y"`
	F2 uint32                   `orm:"row,index=ri77_3_idx"`
	F3 *string                  `orm:"user,size=100,oneof='it''s' 'x,y',default='it''s'"`
	F4 string                   `orm:"primary,size=20,default='x',index=ri77_2_idx:desc"`
	F5 *orm.TimeOfDay           `orm:"HOSP,index=ri77_2_idx:desc"`
	F6 *orm.TimeOfDay           `orm:"count,index=ri77_2_idx"`
	F7 uint32                   `orm:"select"`
	F8 *int16                   `orm:"name"`
	F9 *time.Time               `orm:"rank"`
}

func (Rand77V3) TableName() string { return "orm_rand_77" }

type Rand78V0 struct {
	ID int64
	F0 *int32 `orm:"user"`
	F1 *bool  `orm:"key,default=false,index=ri78_0_idx:desc"`
}

func (Rand78V0) TableName() string { return "orm_rand_78" }

type Rand78V1 struct {
	ID int64
	F0 *int32    `orm:"user"`
	F1 *bool     `orm:"key,default=false,index=ri78_0_idx:desc"`
	F2 *orm.Date `orm:"type_"`
	F3 *uint32   `orm:"size_"`
	F4 bool      `orm:"group,index=ri78_1_idx"`
}

func (Rand78V1) TableName() string { return "orm_rand_78" }

type Rand78V2 struct {
	ID int64
	F0 *int32     `orm:"user"`
	F1 *bool      `orm:"key,default=false,index=ri78_0_idx:desc"`
	F2 *orm.Date  `orm:"type_"`
	F3 *uint32    `orm:"size_"`
	F4 bool       `orm:"group,index=ri78_1_idx"`
	F5 *string    `orm:"from_date,size=20,index=ri78_2_idx"`
	F6 string     `orm:"select,size=50,default='x'"`
	F7 *int64     `orm:"limit"`
	F8 *uuid.UUID `orm:"name"`
}

func (Rand78V2) TableName() string { return "orm_rand_78" }

type Rand78V3 struct {
	ID  int64
	F0  *int32     `orm:"user"`
	F1  *bool      `orm:"key,default=false,index=ri78_0_idx:desc"`
	F2  *orm.Date  `orm:"type_"`
	F3  *uint32    `orm:"size_"`
	F4  bool       `orm:"group,index=ri78_1_idx,index=ri78_3_idx"`
	F5  *string    `orm:"from_date,size=20,index=ri78_2_idx"`
	F6  string     `orm:"select,size=50,default='x'"`
	F7  *int64     `orm:"limit"`
	F8  *uuid.UUID `orm:"name"`
	F9  int64      `orm:"ชื่อ_ไทย"`
	F10 *uuid.UUID `orm:"rank"`
	F11 *time.Time `orm:"สถานะ"`
}

func (Rand78V3) TableName() string { return "orm_rand_78" }

type Rand79V0 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 uint32                   `orm:"a1,index=ri79_0_idx"`
	F1 orm.JSON[map[string]int] `orm:"key"`
}

func (Rand79V0) TableName() string { return "orm_rand_79" }

type Rand79V1 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 uint32                   `orm:"a1,index=ri79_0_idx"`
	F1 orm.JSON[map[string]int] `orm:"key"`
	F2 float64                  `orm:"HOSP"`
}

func (Rand79V1) TableName() string { return "orm_rand_79" }

type Rand79V2 struct {
	Ka string                   `orm:"pk,size=10"`
	Kb int32                    `orm:"pk"`
	F0 uint32                   `orm:"a1,index=ri79_0_idx,index=ri79_2_idx"`
	F1 orm.JSON[map[string]int] `orm:"key"`
	F2 float64                  `orm:"HOSP"`
	F3 *float64                 `orm:"values,comment=50% x; -- y"`
	F4 *int16                   `orm:"limit,index=ri79_2_idx:desc"`
}

func (Rand79V2) TableName() string { return "orm_rand_79" }

type Rand79V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 uint32                    `orm:"a1,index=ri79_0_idx,index=ri79_2_idx"`
	F1 orm.JSON[map[string]int]  `orm:"key"`
	F2 float64                   `orm:"HOSP"`
	F3 *float64                  `orm:"values,comment=50% x; -- y"`
	F4 *int16                    `orm:"limit,index=ri79_2_idx:desc"`
	F5 int16                     `orm:"from_date,comment=ชื่อ: ไทย"`
	F6 *orm.JSON[map[string]int] `orm:"user"`
	F7 *orm.TimeOfDay            `orm:"name"`
	F8 uint32                    `db:"index"`
}

func (Rand79V3) TableName() string { return "orm_rand_79" }

var randTables = [][]randModel{
	{randStep([]Rand0V0{{F0: orm.NewDate(1909, 2, 7), F1: "a"}, {F0: orm.NewDate(2099, 2, 15), F1: "a "}, {F0: orm.NewDate(2051, 2, 27), F1: "\\"}}), randStep([]Rand0V1{{F0: orm.NewDate(1927, 2, 28), F1: "A", F3: true, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}, {F0: orm.NewDate(1954, 2, 7), F1: "a ", F3: false, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: orm.NewDate(2061, 2, 7), F1: "", F3: false}}), randStep([]Rand0V2{{F0: orm.NewDate(2051, 2, 10), F1: "\\", F3: true, F6: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 810223000, time.UTC))), F7: new(uuid.UUID(uuid.NewV7())), F8: new(int64(9223372036854775807))}, {F0: orm.NewDate(1918, 2, 3), F1: "\\", F2: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 16262000, time.UTC))), F3: false, F5: new(int32(-3)), F6: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 908618000, time.UTC))), F8: new(int64(5))}, {F0: orm.NewDate(1958, 2, 27), F1: "\\", F2: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 775342000, time.UTC))), F3: true, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F5: new(int32(-3))}}), randStep([]Rand0V3{{F0: orm.NewDate(2005, 2, 15), F1: "a", F3: false, F5: new(int32(1)), F8: new(int64(5)), F9: 0, F10: true, F11: -9}, {F0: orm.NewDate(2021, 2, 12), F1: "", F2: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 627439000, time.UTC))), F3: true, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 475100000, time.UTC))), F7: new(uuid.UUID(uuid.NewV7())), F8: new(int64(0)), F9: 5, F10: false, F11: -7}, {F0: orm.NewDate(2075, 2, 16), F1: "A", F2: new(time.Time(time.Date(1974, 3, 4, 5, 6, 7, 905416000, time.UTC))), F3: false, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F5: new(int32(2)), F6: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 84097000, time.UTC))), F9: 5, F10: false, F11: 1}})},
	{randStep([]Rand1V0{{ID: uuid.NewV7(), F0: 9223372036854775807, F1: 0}, {ID: uuid.NewV7(), F0: 5, F1: 4294967295}, {ID: uuid.NewV7(), F0: 5, F1: 0}}), randStep([]Rand1V1{{ID: uuid.NewV7(), F0: -9223372036854775808, F1: 4294967295, F2: 9223372036854775807, F4: -3, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {ID: uuid.NewV7(), F0: 9223372036854775807, F1: 4294967295, F2: 9223372036854775807, F4: -8}, {ID: uuid.NewV7(), F0: -9223372036854775808, F1: 4294967295, F2: 5, F4: 9}}), randStep([]Rand1V2{{ID: uuid.NewV7(), F0: -9223372036854775808, F1: 4294967295, F2: -9223372036854775808, F4: -1, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F6: true, F7: 3}, {ID: uuid.NewV7(), F0: 0, F1: 0, F2: 9223372036854775807, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 6})), F4: -5, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F6: true, F7: 3}, {ID: uuid.NewV7(), F0: 5, F1: 4294967295, F2: 5, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 1})), F4: -6, F6: false, F7: -7}}), randStep([]Rand1V3{{ID: uuid.NewV7(), F0: 0, F1: 4294967295, F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 8})), F4: 5, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F6: true, F7: -2, F8: new(orm.Date(orm.NewDate(2043, 2, 10))), F9: 0, F10: -2.25}, {ID: uuid.NewV7(), F0: 5, F1: 4294967295, F2: 0, F4: -5, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F6: false, F7: 9, F8: new(orm.Date(orm.NewDate(2005, 2, 18))), F9: 0, F10: 0}, {ID: uuid.NewV7(), F0: 9223372036854775807, F1: 0, F2: -9223372036854775808, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 8})), F4: 9, F6: true, F7: -4, F9: 4294967295, F10: 1e+300}})},
	{randStep([]Rand2V0{{F0: -3, F1: new(int64(0)), F2: orm.NewJSON(map[string]int{"a": 8}), F3: -32768}, {F0: 8, F1: new(int64(0)), F2: orm.NewJSON(map[string]int{"a": 3}), F3: 32767}, {F0: 2, F1: new(int64(5)), F2: orm.NewJSON(map[string]int{"a": 9}), F3: 0}}), randStep([]Rand2V1{{F0: 8, F1: new(int64(0)), F2: orm.NewJSON(map[string]int{"a": 3}), F3: 0, F4: -9223372036854775808, F5: 1}, {F0: -3, F1: new(int64(5)), F2: orm.NewJSON(map[string]int{"a": 5}), F3: -32768, F4: 5, F5: -3}, {F0: -3, F1: new(int64(9223372036854775807)), F2: orm.NewJSON(map[string]int{"a": 1}), F3: -32768, F4: -9223372036854775808, F5: -3}}), randStep([]Rand2V2{{F0: 2, F1: new(int64(0)), F2: orm.NewJSON(map[string]int{"a": 9}), F3: -32768, F4: -9223372036854775808, F5: -3, F6: new(int32(2)), F7: new(uuid.UUID(uuid.NewV7())), F8: -3, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 6}))}, {F0: 9, F1: new(int64(5)), F2: orm.NewJSON(map[string]int{"a": 4}), F3: 0, F4: -9223372036854775808, F5: -3, F6: new(int32(1)), F7: new(uuid.UUID(uuid.NewV7())), F8: 2}, {F0: 1, F1: new(int64(5)), F2: orm.NewJSON(map[string]int{"a": 6}), F3: -32768, F4: 9223372036854775807, F5: 1, F6: new(int32(1)), F7: new(uuid.UUID(uuid.NewV7())), F8: 2, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 5}))}}), randStep([]Rand2V3{{F0: 3, F1: new(int64(9223372036854775807)), F2: orm.NewJSON(map[string]int{"a": 3}), F3: 32767, F4: -9223372036854775808, F5: 2, F6: new(int32(1)), F8: 1, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 7})), F10: new(int64(-9223372036854775808))}, {F0: -3, F1: new(int64(-9223372036854775808)), F2: orm.NewJSON(map[string]int{"a": 1}), F3: 0, F4: 5, F5: 2, F6: new(int32(-3)), F7: new(uuid.UUID(uuid.NewV7())), F8: 2, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 1})), F10: new(int64(-9223372036854775808))}, {F0: 8, F1: new(int64(-9223372036854775808)), F2: orm.NewJSON(map[string]int{"a": 6}), F3: -32768, F4: 9223372036854775807, F5: 2, F6: new(int32(2)), F7: new(uuid.UUID(uuid.NewV7())), F8: -3, F10: new(int64(9223372036854775807))}})},
	{randStep([]Rand3V0{{F0: new(uuid.UUID(uuid.NewV7()))}, {F1: new(bool(false))}, {F1: new(bool(true))}}), randStep([]Rand3V1{{F0: new(uuid.UUID(uuid.NewV7())), F1: new(bool(true)), F2: "b"}, {F0: new(uuid.UUID(uuid.NewV7())), F2: "a"}, {F0: new(uuid.UUID(uuid.NewV7())), F2: "b"}}), randStep([]Rand3V2{{F0: new(uuid.UUID(uuid.NewV7())), F2: "a", F3: 0, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F5: 9223372036854775807}, {F0: new(uuid.UUID(uuid.NewV7())), F2: "b", F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F5: -9223372036854775808}, {F0: new(uuid.UUID(uuid.NewV7())), F1: new(bool(true)), F2: "b", F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F5: 0}}), randStep([]Rand3V3{{F0: new(uuid.UUID(uuid.NewV7())), F1: new(bool(false)), F2: "b", F3: 4294967295, F5: 0, F6: -2, F8: -3}, {F1: new(bool(false)), F2: "b", F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F5: 9223372036854775807, F6: 1, F8: -3}, {F0: new(uuid.UUID(uuid.NewV7())), F2: "b", F3: 4294967295, F5: 9223372036854775807, F6: 9, F8: 1}})},
	{randStep([]Rand4V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 5})), F1: 0, F2: new(float64(-2.25))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 7})), F1: 32767, F2: new(float64(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 6})), F1: 32767}}), randStep([]Rand4V1{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 2})), F1: 0, F3: 0}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 0})), F1: 0, F3: -32768}, {F1: -32768, F2: new(float64(1.5)), F3: -32768}}), randStep([]Rand4V2{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 7})), F1: 0, F2: new(float64(1e+300)), F3: 0, F4: "ก ไก่", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 6})), F7: 0}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 8})), F1: 32767, F2: new(float64(0)), F3: 32767, F4: "a", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 7})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 6})), F7: 0}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 2})), F1: 0, F2: new(float64(1.5)), F3: 32767, F4: "", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 2})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 0})), F7: 0}}), randStep([]Rand4V3{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 3})), F1: -32768, F2: new(float64(1e+300)), F3: -32768, F4: "39", F7: 4294967295, F8: new(int32(-7)), F9: 0}, {F1: -32768, F3: 0, F4: "a ", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 7})), F7: 4294967295, F8: new(int32(6)), F9: -32768}, {F1: -32768, F2: new(float64(0)), F3: 32767, F4: "it's", F7: 4294967295, F8: new(int32(3)), F9: 32767}})},
	{randStep([]Rand5V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 8})), F2: time.Date(1997, 3, 4, 5, 6, 7, 804112000, time.UTC)}, {F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F2: time.Date(2013, 3, 4, 5, 6, 7, 966078000, time.UTC)}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 6})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F2: time.Date(2002, 3, 4, 5, 6, 7, 692300000, time.UTC)}}), randStep([]Rand5V1{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 9})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F2: time.Date(2009, 3, 4, 5, 6, 7, 574885000, time.UTC)}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 2})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F2: time.Date(2037, 3, 4, 5, 6, 7, 750136000, time.UTC), F3: new(uint32(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 3})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F2: time.Date(2002, 3, 4, 5, 6, 7, 501098000, time.UTC), F3: new(uint32(4294967295))}}), randStep([]Rand5V2{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 0})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F2: time.Date(2010, 3, 4, 5, 6, 7, 792833000, time.UTC), F3: new(uint32(4294967295)), F4: -3, F5: new(int32(-9)), F6: -32768}, {F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F2: time.Date(2020, 3, 4, 5, 6, 7, 124021000, time.UTC), F3: new(uint32(0)), F4: 2, F5: new(int32(-1)), F6: -32768}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 0})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F2: time.Date(1989, 3, 4, 5, 6, 7, 422762000, time.UTC), F3: new(uint32(0)), F4: 2, F6: 32767}}), randStep([]Rand5V3{{F2: time.Date(2028, 3, 4, 5, 6, 7, 254119000, time.UTC), F3: new(uint32(4294967295)), F4: 1, F5: new(int32(-6)), F6: 32767, F7: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 688750000, time.UTC))), F8: false, F9: new(orm.Date(orm.NewDate(1917, 2, 24))), F10: false}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 9})), F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F2: time.Date(2024, 3, 4, 5, 6, 7, 594336000, time.UTC), F4: 1, F6: -32768, F8: false, F10: true}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 5})), F2: time.Date(2027, 3, 4, 5, 6, 7, 938607000, time.UTC), F3: new(uint32(4294967295)), F4: 1, F6: 32767, F8: false, F10: false}})},
	{randStep([]Rand6V0{{F0: 0, F2: 1.5}, {F0: 5, F1: new(uuid.UUID(uuid.NewV7())), F2: -2.25}, {F0: -9223372036854775808, F1: new(uuid.UUID(uuid.NewV7())), F2: 1.5}}), randStep([]Rand6V1{{F0: 0, F1: new(uuid.UUID(uuid.NewV7())), F2: 0, F3: 5, F4: new(orm.Date(orm.NewDate(2049, 2, 13)))}, {F0: 9223372036854775807, F2: 0, F3: 8, F4: new(orm.Date(orm.NewDate(1992, 2, 11))), F5: new(orm.Date(orm.NewDate(2100, 2, 2)))}, {F0: 5, F1: new(uuid.UUID(uuid.NewV7())), F2: 1.5, F3: -4, F5: new(orm.Date(orm.NewDate(2071, 2, 15)))}}), randStep([]Rand6V2{{F0: 9223372036854775807, F1: new(uuid.UUID(uuid.NewV7())), F2: 0, F3: -7, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F7: 0, F8: new(uint32(0))}, {F0: 5, F1: new(uuid.UUID(uuid.NewV7())), F2: -2.25, F3: 7, F4: new(orm.Date(orm.NewDate(2095, 2, 19))), F5: new(orm.Date(orm.NewDate(2066, 2, 27))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F7: 5}, {F0: 9223372036854775807, F1: new(uuid.UUID(uuid.NewV7())), F2: 1e+300, F3: -8, F5: new(orm.Date(orm.NewDate(2078, 2, 7))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F7: 0, F8: new(uint32(0))}}), randStep([]Rand6V3{{F0: 0, F2: 0, F3: 8, F4: new(orm.Date(orm.NewDate(2007, 2, 15))), F7: 5, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: 0, F1: new(uuid.UUID(uuid.NewV7())), F2: 0, F3: 1, F4: new(orm.Date(orm.NewDate(2051, 2, 6))), F5: new(orm.Date(orm.NewDate(2000, 2, 27))), F7: 9223372036854775807, F8: new(uint32(0)), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {F0: 0, F1: new(uuid.UUID(uuid.NewV7())), F2: 1e+300, F3: -3, F4: new(orm.Date(orm.NewDate(2094, 2, 10))), F5: new(orm.Date(orm.NewDate(2025, 2, 21))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F7: 0, F8: new(uint32(4294967295)), F10: new(string(""))}})},
	{randStep([]Rand7V0{{Ka: "k0", Kb: 1, F0: []byte{0, 255, 65}}, {Ka: "k0", Kb: 2, F0: []byte{0, 255, 217}, F1: new(int16(-3))}, {Ka: "k0", Kb: 3, F0: []byte{0, 255, 133}, F2: new(float64(1e+300))}}), randStep([]Rand7V1{{Ka: "k1", Kb: 1, F0: []byte{0, 255, 115}, F3: 0}, {Ka: "k1", Kb: 2, F0: []byte{0, 255, 12}, F1: new(int16(2)), F2: new(float64(-2.25)), F3: -9223372036854775808, F4: new(time.Time(time.Date(1998, 3, 4, 5, 6, 7, 585231000, time.UTC)))}, {Ka: "k1", Kb: 3, F0: []byte{0, 255, 180}, F1: new(int16(2)), F3: 5}}), randStep([]Rand7V2{{Ka: "k2", Kb: 1, F0: []byte{0, 255, 157}, F1: new(int16(1)), F2: new(float64(0)), F3: 5, F4: new(time.Time(time.Date(2022, 3, 4, 5, 6, 7, 285215000, time.UTC))), F5: 1, F7: 5, F8: new(orm.Date(orm.NewDate(1983, 2, 9)))}, {Ka: "k2", Kb: 2, F0: []byte{0, 255, 37}, F3: 5, F4: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 854759000, time.UTC))), F5: -3, F6: new(uint32(4294967295)), F7: 9223372036854775807, F8: new(orm.Date(orm.NewDate(1992, 2, 1)))}, {Ka: "k2", Kb: 3, F0: []byte{0, 255, 110}, F1: new(int16(-3)), F3: 9223372036854775807, F4: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 289588000, time.UTC))), F5: 1, F6: new(uint32(4294967295)), F7: 9223372036854775807, F8: new(orm.Date(orm.NewDate(1998, 2, 2)))}}), randStep([]Rand7V3{{Ka: "k3", Kb: 1, F0: []byte{0, 255, 201}, F2: new(float64(0)), F3: 5, F5: 1, F6: new(uint32(4294967295)), F7: 0, F8: new(orm.Date(orm.NewDate(2075, 2, 6))), F9: new(uuid.UUID(uuid.NewV7())), F10: 1.5}, {Ka: "k3", Kb: 2, F0: []byte{0, 255, 81}, F2: new(float64(-2.25)), F3: 5, F4: new(time.Time(time.Date(2017, 3, 4, 5, 6, 7, 785348000, time.UTC))), F5: -3, F6: new(uint32(0)), F7: 0, F9: new(uuid.UUID(uuid.NewV7())), F10: 1.5}, {Ka: "k3", Kb: 3, F0: []byte{0, 255, 32}, F1: new(int16(1)), F2: new(float64(-2.25)), F3: -9223372036854775808, F4: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 809614000, time.UTC))), F5: -3, F6: new(uint32(0)), F7: 9223372036854775807, F8: new(orm.Date(orm.NewDate(1913, 2, 12))), F10: 1e+300}})},
	{randStep([]Rand8V0{{Ka: "k0", Kb: 1, F2: 0}, {Ka: "k0", Kb: 2, F2: 0}, {Ka: "k0", Kb: 3, F2: 0}}), randStep([]Rand8V1{{Ka: "k1", Kb: 1, F2: 4294967295, F3: 1.5, F4: "b"}, {Ka: "k1", Kb: 2, F2: 0, F3: -2.25, F4: "b", F5: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 3, F2: 0, F3: -2.25, F4: "a"}}), randStep([]Rand8V2{{Ka: "k2", Kb: 1, F2: 4294967295, F3: 1e+300, F4: "a", F5: new(uuid.UUID(uuid.NewV7())), F6: 0, F7: new(int64(9223372036854775807))}, {Ka: "k2", Kb: 2, F2: 4294967295, F3: 0, F4: "b", F6: 4294967295, F7: new(int64(0))}, {Ka: "k2", Kb: 3, F2: 4294967295, F3: -2.25, F4: "a", F5: new(uuid.UUID(uuid.NewV7())), F6: 0, F7: new(int64(9223372036854775807))}}), randStep([]Rand8V3{{Ka: "k3", Kb: 1, F2: 0, F3: 1.5, F4: "a", F5: new(uuid.UUID(uuid.NewV7())), F6: 0, F7: new(int64(5)), F8: -2}, {Ka: "k3", Kb: 2, F2: 4294967295, F3: 1e+300, F4: "b", F5: new(uuid.UUID(uuid.NewV7())), F6: 0, F7: new(int64(9223372036854775807)), F8: 3}, {Ka: "k3", Kb: 3, F2: 4294967295, F3: -2.25, F4: "a", F6: 0, F8: 3}})},
	{randStep([]Rand9V0{{Ka: "k0", Kb: 1, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {Ka: "k0", Kb: 2, F1: new(orm.Date(orm.NewDate(2048, 2, 11))), F2: new(float64(1.5))}, {Ka: "k0", Kb: 3, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F1: new(orm.Date(orm.NewDate(1917, 2, 22)))}}), randStep([]Rand9V1{{Ka: "k1", Kb: 1, F1: new(orm.Date(orm.NewDate(1910, 2, 17))), F2: new(float64(1e+300)), F3: 5, F5: 0}, {Ka: "k1", Kb: 2, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F2: new(float64(-2.25)), F3: 1, F5: 1e+300}, {Ka: "k1", Kb: 3, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F2: new(float64(1e+300)), F3: -6, F5: 1.5}}), randStep([]Rand9V2{{Ka: "k2", Kb: 1, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F2: new(float64(1e+300)), F3: -2, F5: 1e+300, F6: 0}, {Ka: "k2", Kb: 2, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F1: new(orm.Date(orm.NewDate(1916, 2, 26))), F2: new(float64(-2.25)), F3: -4, F5: 0, F6: 4294967295}, {Ka: "k2", Kb: 3, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F1: new(orm.Date(orm.NewDate(1930, 2, 14))), F3: 3, F5: 1e+300, F6: 4294967295}}), randStep([]Rand9V3{{Ka: "k3", Kb: 1, F1: new(orm.Date(orm.NewDate(2079, 2, 11))), F2: new(float64(-2.25)), F3: -3, F4: new(uuid.UUID(uuid.NewV7())), F5: 1.5, F6: 0, F7: -32768}, {Ka: "k3", Kb: 2, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F3: -1, F4: new(uuid.UUID(uuid.NewV7())), F5: -2.25, F6: 4294967295, F7: -32768}, {Ka: "k3", Kb: 3, F3: 2, F4: new(uuid.UUID(uuid.NewV7())), F5: 1e+300, F6: 0, F7: -32768}})},
	{randStep([]Rand10V0{{ID: uuid.NewV7(), F0: time.Date(2005, 3, 4, 5, 6, 7, 307186000, time.UTC), F1: 0, F2: 0}, {ID: uuid.NewV7(), F0: time.Date(1972, 3, 4, 5, 6, 7, 431520000, time.UTC), F1: 4294967295, F2: 0}, {ID: uuid.NewV7(), F0: time.Date(2003, 3, 4, 5, 6, 7, 406946000, time.UTC), F1: 4294967295, F2: 5}}), randStep([]Rand10V1{{ID: uuid.NewV7(), F0: time.Date(2035, 3, 4, 5, 6, 7, 331384000, time.UTC), F1: 4294967295, F2: -9223372036854775808, F3: -32768, F4: new(orm.Date(orm.NewDate(2001, 2, 14))), F5: new(int64(-9223372036854775808))}, {ID: uuid.NewV7(), F0: time.Date(1978, 3, 4, 5, 6, 7, 69784000, time.UTC), F1: 4294967295, F2: 9223372036854775807, F3: 32767, F4: new(orm.Date(orm.NewDate(2032, 2, 19)))}, {ID: uuid.NewV7(), F0: time.Date(2018, 3, 4, 5, 6, 7, 870700000, time.UTC), F1: 0, F2: 9223372036854775807, F3: -32768, F4: new(orm.Date(orm.NewDate(1921, 2, 1)))}}), randStep([]Rand10V2{{ID: uuid.NewV7(), F0: time.Date(1979, 3, 4, 5, 6, 7, 595459000, time.UTC), F1: 0, F2: 0, F3: 32767, F5: new(int64(5)), F7: true}, {ID: uuid.NewV7(), F0: time.Date(2023, 3, 4, 5, 6, 7, 489023000, time.UTC), F1: 0, F2: 0, F3: 32767, F4: new(orm.Date(orm.NewDate(2042, 2, 4))), F5: new(int64(-9223372036854775808)), F6: new(uuid.UUID(uuid.NewV7())), F7: true}, {ID: uuid.NewV7(), F0: time.Date(1993, 3, 4, 5, 6, 7, 426186000, time.UTC), F1: 0, F2: 9223372036854775807, F3: -32768, F5: new(int64(-9223372036854775808)), F6: new(uuid.UUID(uuid.NewV7())), F7: false}}), randStep([]Rand10V3{{ID: uuid.NewV7(), F0: time.Date(2024, 3, 4, 5, 6, 7, 344758000, time.UTC), F1: 4294967295, F2: 0, F3: 32767, F4: new(orm.Date(orm.NewDate(2043, 2, 5))), F5: new(int64(-9223372036854775808)), F7: false, F9: new(bool(true))}, {ID: uuid.NewV7(), F0: time.Date(2018, 3, 4, 5, 6, 7, 88558000, time.UTC), F1: 4294967295, F2: 9223372036854775807, F3: 0, F5: new(int64(9223372036854775807)), F7: false, F8: new(string("it's")), F9: new(bool(false))}, {ID: uuid.NewV7(), F0: time.Date(2022, 3, 4, 5, 6, 7, 858416000, time.UTC), F1: 0, F2: -9223372036854775808, F3: 32767, F6: new(uuid.UUID(uuid.NewV7())), F7: true, F8: new(string("a ")), F9: new(bool(false))}})},
	{randStep([]Rand11V0{{F0: "a ", F1: true, F3: -9223372036854775808}, {F0: "it's", F1: false, F2: new(uuid.UUID(uuid.NewV7())), F3: -9223372036854775808}, {F0: "\\", F1: true, F2: new(uuid.UUID(uuid.NewV7())), F3: 9223372036854775807}}), randStep([]Rand11V1{{F0: "ก ไก่", F1: false, F3: 0, F4: 0, F6: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}, {F0: "A", F1: true, F2: new(uuid.UUID(uuid.NewV7())), F3: 9223372036854775807, F4: 1e+300, F5: new(int16(0)), F6: false}, {F0: "it's", F1: false, F3: 5, F4: 1.5, F5: new(int16(0)), F6: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}}), randStep([]Rand11V2{{F0: "ก ไก่", F1: true, F3: -9223372036854775808, F4: -2.25, F5: new(int16(-32768)), F6: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F8: 1.5, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F10: 1e+300, F11: 1}, {F0: "57", F1: false, F3: 0, F4: 1.5, F5: new(int16(32767)), F6: false, F8: 1.5, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F10: -2.25, F11: 2}, {F0: "", F1: false, F3: 5, F4: 0, F6: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F8: -2.25, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F10: 1e+300, F11: 1}}), randStep([]Rand11V3{{F0: "a ", F1: false, F2: new(uuid.UUID(uuid.NewV7())), F3: 5, F4: 1.5, F5: new(int16(32767)), F6: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F8: 1.5, F10: 0, F11: -3, F12: new(string("ก ไก่")), F13: 0}, {F0: "ก ไก่", F1: true, F3: 5, F4: -2.25, F6: true, F8: 0, F10: 1e+300, F11: -3, F13: 7}, {F0: "ก ไก่", F1: false, F2: new(uuid.UUID(uuid.NewV7())), F3: 0, F4: 0, F5: new(int16(0)), F6: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: 1e+300, F10: 1.5, F11: 1, F12: new(string("ก ไก่")), F13: -5}})},
	{randStep([]Rand12V0{{F1: "A"}, {F1: "28"}, {F1: "\\"}}), randStep([]Rand12V1{{F0: new(int16(32767)), F1: "it's", F2: "\\", F3: 0}, {F1: "\\", F2: "a", F3: 1.5, F4: new(int64(-9223372036854775808))}, {F0: new(int16(32767)), F1: "a ", F2: "a", F3: 1e+300, F4: new(int64(0))}}), randStep([]Rand12V2{{F0: new(int16(-32768)), F1: "a", F2: "ก ไก่", F3: 1e+300, F4: new(int64(0)), F6: true, F7: new(int64(0))}, {F0: new(int16(0)), F1: "it's", F2: "18", F3: 0, F6: true, F7: new(int64(9223372036854775807))}, {F1: "ก ไก่", F2: "it's", F3: 0, F4: new(int64(5)), F5: new(uuid.UUID(uuid.NewV7())), F6: true}}), randStep([]Rand12V3{{F1: "ก ไก่", F2: "\\", F3: 0, F6: true, F9: new(orm.Date(orm.NewDate(1975, 2, 16)))}, {F0: new(int16(32767)), F1: "58", F2: "a ", F3: 1e+300, F6: false, F7: new(int64(-9223372036854775808)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 6})), F9: new(orm.Date(orm.NewDate(1972, 2, 6)))}, {F1: "\\", F2: "a", F3: 1.5, F4: new(int64(9223372036854775807)), F5: new(uuid.UUID(uuid.NewV7())), F6: true, F7: new(int64(0))}})},
	{randStep([]Rand13V0{{ID: uuid.NewV7(), F0: orm.NewDate(2027, 2, 24), F1: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 682202000, time.UTC))), F3: 0, F4: new(float64(1e+300))}, {ID: uuid.NewV7(), F0: orm.NewDate(1968, 2, 16), F1: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 59098000, time.UTC))), F3: 4294967295, F4: new(float64(0))}, {ID: uuid.NewV7(), F0: orm.NewDate(2064, 2, 5), F1: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 564660000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: 0}}), randStep([]Rand13V1{{ID: uuid.NewV7(), F0: orm.NewDate(1914, 2, 3), F1: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 158836000, time.UTC))), F3: 4294967295, F4: new(float64(1.5)), F5: 9223372036854775807}, {ID: uuid.NewV7(), F0: orm.NewDate(1976, 2, 22), F1: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 836163000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F4: new(float64(1.5)), F5: -9223372036854775808}, {ID: uuid.NewV7(), F0: orm.NewDate(2021, 2, 10), F1: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 964209000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F4: new(float64(1e+300)), F5: -9223372036854775808}}), randStep([]Rand13V2{{ID: uuid.NewV7(), F0: orm.NewDate(2025, 2, 8), F3: 0, F4: new(float64(1e+300)), F5: 0, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {ID: uuid.NewV7(), F0: orm.NewDate(2077, 2, 5), F1: new(time.Time(time.Date(2011, 3, 4, 5, 6, 7, 489441000, time.UTC))), F3: 0, F5: 5, F6: new(int16(1))}, {ID: uuid.NewV7(), F0: orm.NewDate(1913, 2, 1), F2: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F4: new(float64(0)), F5: 5}}), randStep([]Rand13V3{{ID: uuid.NewV7(), F0: orm.NewDate(1955, 2, 14), F1: new(time.Time(time.Date(2031, 3, 4, 5, 6, 7, 961056000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: 0, F4: new(float64(1e+300)), F5: 9223372036854775807, F6: new(int16(-3)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F8: new(int16(0)), F9: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 12834000, time.UTC))), F10: new(uint32(0)), F11: 0}, {ID: uuid.NewV7(), F0: orm.NewDate(2096, 2, 2), F1: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 578065000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F5: -9223372036854775808, F6: new(int16(2)), F8: new(int16(0)), F11: -9223372036854775808}, {ID: uuid.NewV7(), F0: orm.NewDate(2040, 2, 3), F2: new(uuid.UUID(uuid.NewV7())), F3: 4294967295, F4: new(float64(1e+300)), F5: 9223372036854775807, F6: new(int16(-3)), F8: new(int16(-32768)), F9: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 48665000, time.UTC))), F11: 0}})},
	{randStep([]Rand14V0{{Ka: "k0", Kb: 1, F0: new(float64(-2.25))}, {Ka: "k0", Kb: 2, F1: new(int64(-9223372036854775808))}, {Ka: "k0", Kb: 3, F0: new(float64(1e+300)), F1: new(int64(9223372036854775807))}}), randStep([]Rand14V1{{Ka: "k1", Kb: 1, F0: new(float64(0)), F1: new(int64(5)), F2: new(uuid.UUID(uuid.NewV7())), F4: 9223372036854775807}, {Ka: "k1", Kb: 2, F1: new(int64(0)), F2: new(uuid.UUID(uuid.NewV7())), F3: new(uuid.UUID(uuid.NewV7())), F4: 9223372036854775807, F5: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 3, F0: new(float64(1e+300)), F2: new(uuid.UUID(uuid.NewV7())), F3: new(uuid.UUID(uuid.NewV7())), F4: 5, F5: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand14V2{{Ka: "k2", Kb: 1, F0: new(float64(0)), F1: new(int64(5)), F2: new(uuid.UUID(uuid.NewV7())), F4: -9223372036854775808, F6: new(uint32(4294967295)), F7: true}, {Ka: "k2", Kb: 2, F1: new(int64(-9223372036854775808)), F2: new(uuid.UUID(uuid.NewV7())), F4: 9223372036854775807, F7: true}, {Ka: "k2", Kb: 3, F0: new(float64(0)), F1: new(int64(5)), F4: -9223372036854775808, F5: new(uuid.UUID(uuid.NewV7())), F7: false, F9: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand14V3{{Ka: "k3", Kb: 1, F0: new(float64(-2.25)), F1: new(int64(9223372036854775807)), F4: 0, F5: new(uuid.UUID(uuid.NewV7())), F6: new(uint32(4294967295)), F7: true, F8: new(string("\\")), F9: new(uuid.UUID(uuid.NewV7())), F10: 0, F12: 0}, {Ka: "k3", Kb: 2, F0: new(float64(0)), F1: new(int64(-9223372036854775808)), F4: 5, F5: new(uuid.UUID(uuid.NewV7())), F6: new(uint32(4294967295)), F7: true, F8: new(string("a")), F9: new(uuid.UUID(uuid.NewV7())), F10: 1.5, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F12: 0}, {Ka: "k3", Kb: 3, F0: new(float64(-2.25)), F2: new(uuid.UUID(uuid.NewV7())), F4: -9223372036854775808, F7: true, F8: new(string("")), F10: -2.25, F12: 0}})},
	{randStep([]Rand15V0{{Ka: "k0", Kb: 1, F0: time.Date(1995, 3, 4, 5, 6, 7, 77997000, time.UTC), F1: []byte{0, 255, 56}, F3: "A"}, {Ka: "k0", Kb: 2, F0: time.Date(2036, 3, 4, 5, 6, 7, 583136000, time.UTC), F1: []byte{0, 255, 158}, F3: "37"}, {Ka: "k0", Kb: 3, F0: time.Date(1980, 3, 4, 5, 6, 7, 557674000, time.UTC), F1: []byte{0, 255, 57}, F3: "A"}}), randStep([]Rand15V1{{Ka: "k1", Kb: 1, F0: time.Date(2028, 3, 4, 5, 6, 7, 683994000, time.UTC), F1: []byte{0, 255, 172}, F2: new(uint32(0)), F3: "\\", F4: new(time.Time(time.Date(1998, 3, 4, 5, 6, 7, 633343000, time.UTC)))}, {Ka: "k1", Kb: 2, F0: time.Date(1980, 3, 4, 5, 6, 7, 254562000, time.UTC), F1: []byte{0, 255, 159}, F3: "ก ไก่", F4: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 274997000, time.UTC)))}, {Ka: "k1", Kb: 3, F0: time.Date(1995, 3, 4, 5, 6, 7, 853987000, time.UTC), F1: []byte{0, 255, 114}, F2: new(uint32(0)), F3: "a", F4: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 829416000, time.UTC)))}}), randStep([]Rand15V2{{Ka: "k2", Kb: 1, F0: time.Date(2020, 3, 4, 5, 6, 7, 921647000, time.UTC), F1: []byte{0, 255, 129}, F3: "it's", F4: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 251584000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 2, F0: time.Date(1996, 3, 4, 5, 6, 7, 707227000, time.UTC), F1: []byte{0, 255, 42}, F3: "\\", F5: new(uuid.UUID(uuid.NewV7())), F6: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 3, F0: time.Date(1986, 3, 4, 5, 6, 7, 664372000, time.UTC), F1: []byte{0, 255, 196}, F2: new(uint32(4294967295)), F3: "a", F5: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand15V3{{Ka: "k3", Kb: 1, F0: time.Date(1987, 3, 4, 5, 6, 7, 198697000, time.UTC), F1: []byte{0, 255, 196}, F2: new(uint32(4294967295)), F3: "A", F4: new(time.Time(time.Date(2017, 3, 4, 5, 6, 7, 757472000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7())), F8: -2.25}, {Ka: "k3", Kb: 2, F0: time.Date(1975, 3, 4, 5, 6, 7, 939776000, time.UTC), F1: []byte{0, 255, 14}, F3: "A", F5: new(uuid.UUID(uuid.NewV7())), F8: 0, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 4}))}, {Ka: "k3", Kb: 3, F0: time.Date(1994, 3, 4, 5, 6, 7, 200283000, time.UTC), F1: []byte{0, 255, 230}, F3: "ก ไก่", F4: new(time.Time(time.Date(1992, 3, 4, 5, 6, 7, 74072000, time.UTC))), F6: new(uuid.UUID(uuid.NewV7())), F8: 1.5}})},
	{randStep([]Rand16V0{{ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(1987, 2, 25))), F1: -1, F3: new(uint32(4294967295))}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(1992, 2, 19))), F1: 9, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F3: new(uint32(4294967295))}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(2023, 2, 21))), F1: -1, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}}), randStep([]Rand16V1{{ID: uuid.NewV7(), F1: 2, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F5: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F1: -9, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F3: new(uint32(0)), F5: new(uuid.UUID(uuid.NewV7())), F7: new(bool(false))}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(2072, 2, 14))), F1: -1, F5: new(uuid.UUID(uuid.NewV7())), F6: new(uint32(0)), F7: new(bool(true))}}), randStep([]Rand16V2{{ID: uuid.NewV7(), F1: 5, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F3: new(uint32(0)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 7})), F9: false}, {ID: uuid.NewV7(), F1: 2, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F3: new(uint32(4294967295)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 9})), F7: new(bool(false)), F9: false}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(2019, 2, 7))), F1: -9, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F3: new(uint32(0)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 8})), F6: new(uint32(0)), F7: new(bool(false)), F9: false}}), randStep([]Rand16V3{{ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(1979, 2, 12))), F1: 3, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F3: new(uint32(0)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 2})), F7: new(bool(true)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 3})), F9: false, F10: false, F12: new(int16(2))}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(1985, 2, 23))), F1: -5, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F5: new(uuid.UUID(uuid.NewV7())), F6: new(uint32(0)), F7: new(bool(true)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 4})), F9: false, F10: true, F11: new(uuid.UUID(uuid.NewV7())), F12: new(int16(2))}, {ID: uuid.NewV7(), F0: new(orm.Date(orm.NewDate(2017, 2, 20))), F1: -4, F3: new(uint32(0)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 2})), F5: new(uuid.UUID(uuid.NewV7())), F6: new(uint32(4294967295)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 2})), F9: false, F10: true, F12: new(int16(-3))}})},
	{randStep([]Rand17V0{{F0: 5, F2: []byte{0, 255, 128}}, {F0: 5, F1: new(int32(8)), F2: []byte{0, 255, 137}}, {F0: 0, F1: new(int32(3)), F2: []byte{0, 255, 22}}}), randStep([]Rand17V1{{F0: -9223372036854775808, F1: new(int32(6)), F2: []byte{0, 255, 115}, F4: 0}, {F0: 9223372036854775807, F1: new(int32(0)), F2: []byte{0, 255, 217}, F3: new(bool(false)), F4: 4294967295}, {F0: 5, F1: new(int32(-9)), F2: []byte{0, 255, 61}, F3: new(bool(true)), F4: 0}}), randStep([]Rand17V2{{F0: 0, F2: []byte{0, 255, 162}, F3: new(bool(false)), F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 1})), F8: 7, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 9}))}, {F0: 9223372036854775807, F2: []byte{0, 255, 74}, F3: new(bool(true)), F4: 4294967295, F8: 9}, {F0: 5, F2: []byte{0, 255, 171}, F3: new(bool(true)), F4: 4294967295, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 1})), F8: 9, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 6}))}}), randStep([]Rand17V3{{F0: 9223372036854775807, F2: []byte{0, 255, 253}, F3: new(bool(true)), F4: 0, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 0})), F7: new(orm.Date(orm.NewDate(1932, 2, 12))), F8: -7, F10: new(orm.Date(orm.NewDate(2084, 2, 18))), F11: new(string("a "))}, {F0: 5, F1: new(int32(7)), F2: []byte{0, 255, 167}, F3: new(bool(true)), F4: 0, F8: -8, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 3})), F10: new(orm.Date(orm.NewDate(1907, 2, 3)))}, {F0: 5, F1: new(int32(-8)), F2: []byte{0, 255, 195}, F4: 0, F7: new(orm.Date(orm.NewDate(1959, 2, 6))), F8: -7, F11: new(string(""))}})},
	{randStep([]Rand18V0{{F0: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 35263000, time.UTC))), F1: orm.TimeOfDay{Hour: 1, Microsecond: 4}}, {F1: orm.TimeOfDay{Hour: 9, Microsecond: 6}}, {F1: orm.TimeOfDay{Hour: 2, Microsecond: 9}}}), randStep([]Rand18V1{{F1: orm.TimeOfDay{Hour: 19, Microsecond: 0}, F2: -32768, F4: 4294967295, F5: true}, {F1: orm.TimeOfDay{Hour: 0, Microsecond: 7}, F2: 32767, F4: 0, F5: false}, {F1: orm.TimeOfDay{Hour: 17, Microsecond: 8}, F2: -32768, F4: 0, F5: false}}), randStep([]Rand18V2{{F0: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 628388000, time.UTC))), F1: orm.TimeOfDay{Hour: 15, Microsecond: 2}, F2: 0, F4: 0, F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 0}))}, {F1: orm.TimeOfDay{Hour: 23, Microsecond: 6}, F2: 32767, F3: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 84878000, time.UTC))), F4: 4294967295, F5: false, F6: new(int16(-32768)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 5}))}, {F1: orm.TimeOfDay{Hour: 18, Microsecond: 6}, F2: 0, F4: 4294967295, F5: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}}), randStep([]Rand18V3{{F0: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 104545000, time.UTC))), F1: orm.TimeOfDay{Hour: 7, Microsecond: 1}, F2: -32768, F3: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 574716000, time.UTC))), F4: 0, F5: false, F6: new(int16(32767)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 4})), F10: new(orm.Date(orm.NewDate(2054, 2, 22))), F11: "b", F12: new(uuid.UUID(uuid.NewV7()))}, {F1: orm.TimeOfDay{Hour: 6, Microsecond: 2}, F2: -32768, F3: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 996185000, time.UTC))), F4: 0, F5: false, F6: new(int16(0)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 0})), F11: "a", F12: new(uuid.UUID(uuid.NewV7())), F13: new(uuid.UUID(uuid.NewV7()))}, {F1: orm.TimeOfDay{Hour: 18, Microsecond: 7}, F2: 32767, F4: 4294967295, F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: new(uuid.UUID(uuid.NewV7())), F10: new(orm.Date(orm.NewDate(2003, 2, 15))), F11: "a", F13: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand19V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 9})), F1: 1e+300, F2: orm.TimeOfDay{Hour: 15, Microsecond: 9}, F3: time.Date(1996, 3, 4, 5, 6, 7, 894142000, time.UTC)}, {F1: 1.5, F2: orm.TimeOfDay{Hour: 14, Microsecond: 6}, F3: time.Date(1972, 3, 4, 5, 6, 7, 581059000, time.UTC)}, {F1: -2.25, F2: orm.TimeOfDay{Hour: 1, Microsecond: 9}, F3: time.Date(2021, 3, 4, 5, 6, 7, 331680000, time.UTC)}}), randStep([]Rand19V1{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 9})), F1: 1.5, F2: orm.TimeOfDay{Hour: 9, Microsecond: 6}, F3: time.Date(1978, 3, 4, 5, 6, 7, 363488000, time.UTC), F4: 1, F5: 1.5, F6: new(uint32(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 9})), F1: 1e+300, F2: orm.TimeOfDay{Hour: 19, Microsecond: 7}, F3: time.Date(1988, 3, 4, 5, 6, 7, 401846000, time.UTC), F4: 2, F5: -2.25}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 0})), F1: -2.25, F2: orm.TimeOfDay{Hour: 3, Microsecond: 3}, F3: time.Date(1992, 3, 4, 5, 6, 7, 317236000, time.UTC), F4: 2, F5: 1e+300}}), randStep([]Rand19V2{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 7})), F1: 1e+300, F2: orm.TimeOfDay{Hour: 15, Microsecond: 0}, F3: time.Date(2028, 3, 4, 5, 6, 7, 733992000, time.UTC), F4: 2, F5: 0, F6: new(uint32(0)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {F1: 1e+300, F2: orm.TimeOfDay{Hour: 10, Microsecond: 9}, F3: time.Date(1987, 3, 4, 5, 6, 7, 433630000, time.UTC), F4: -3, F5: -2.25, F6: new(uint32(4294967295)), F8: new(float64(-2.25))}, {F1: 0, F2: orm.TimeOfDay{Hour: 3, Microsecond: 1}, F3: time.Date(2033, 3, 4, 5, 6, 7, 65424000, time.UTC), F4: 2, F5: 1.5, F6: new(uint32(4294967295)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}}), randStep([]Rand19V3{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 0})), F1: -2.25, F2: orm.TimeOfDay{Hour: 19, Microsecond: 9}, F3: time.Date(2036, 3, 4, 5, 6, 7, 52750000, time.UTC), F4: 1, F5: 1.5, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 3})), F1: 1e+300, F2: orm.TimeOfDay{Hour: 1, Microsecond: 5}, F3: time.Date(1998, 3, 4, 5, 6, 7, 70247000, time.UTC), F4: 1, F5: -2.25, F6: new(uint32(0)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F8: new(float64(-2.25))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 9})), F1: 1.5, F2: orm.TimeOfDay{Hour: 3, Microsecond: 5}, F3: time.Date(2009, 3, 4, 5, 6, 7, 58852000, time.UTC), F4: 1, F5: 1e+300, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F8: new(float64(1.5)), F9: new(int64(5))}})},
	{randStep([]Rand20V0{{F0: true, F1: orm.NewJSON(map[string]int{"a": 2})}, {F0: false, F1: orm.NewJSON(map[string]int{"a": 9})}, {F0: true, F1: orm.NewJSON(map[string]int{"a": 6}), F2: new(int32(-9)), F3: new(string("it's"))}}), randStep([]Rand20V1{{F0: true, F1: orm.NewJSON(map[string]int{"a": 4}), F3: new(string("it's")), F4: 8, F5: new(int64(-9223372036854775808)), F7: new(int32(4))}, {F0: false, F1: orm.NewJSON(map[string]int{"a": 3}), F2: new(int32(3)), F3: new(string("x,y")), F4: -8, F5: new(int64(-9223372036854775808)), F6: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 863287000, time.UTC)))}, {F0: false, F1: orm.NewJSON(map[string]int{"a": 1}), F3: new(string("x,y")), F4: -6, F6: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 909020000, time.UTC))), F7: new(int32(-4))}}), randStep([]Rand20V2{{F0: true, F1: orm.NewJSON(map[string]int{"a": 7}), F4: -9, F6: new(time.Time(time.Date(2022, 3, 4, 5, 6, 7, 161248000, time.UTC))), F7: new(int32(2)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 2})), F9: new(uuid.UUID(uuid.NewV7())), F10: new(bool(false))}, {F0: false, F1: orm.NewJSON(map[string]int{"a": 4}), F2: new(int32(-1)), F3: new(string("it's")), F4: 8, F6: new(time.Time(time.Date(1974, 3, 4, 5, 6, 7, 269760000, time.UTC))), F7: new(int32(-8))}, {F0: true, F1: orm.NewJSON(map[string]int{"a": 3}), F4: -5, F5: new(int64(9223372036854775807)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 2})), F9: new(uuid.UUID(uuid.NewV7())), F10: new(bool(true))}}), randStep([]Rand20V3{{F0: true, F1: orm.NewJSON(map[string]int{"a": 4}), F3: new(string("it's")), F4: 0, F7: new(int32(6)), F9: new(uuid.UUID(uuid.NewV7())), F11: -32768, F12: new(uuid.UUID(uuid.NewV7())), F13: new(uuid.UUID(uuid.NewV7()))}, {F0: true, F1: orm.NewJSON(map[string]int{"a": 3}), F2: new(int32(-4)), F3: new(string("it's")), F4: 9, F5: new(int64(9223372036854775807)), F6: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 309975000, time.UTC))), F7: new(int32(7)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 4})), F9: new(uuid.UUID(uuid.NewV7())), F10: new(bool(false)), F11: 32767, F13: new(uuid.UUID(uuid.NewV7()))}, {F0: true, F1: orm.NewJSON(map[string]int{"a": 4}), F3: new(string("x,y")), F4: 8, F6: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 519539000, time.UTC))), F7: new(int32(1)), F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F11: 32767, F12: new(uuid.UUID(uuid.NewV7())), F13: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand21V0{{F0: time.Date(2031, 3, 4, 5, 6, 7, 857298000, time.UTC), F1: 8, F2: "A", F4: ""}, {F0: time.Date(2014, 3, 4, 5, 6, 7, 574042000, time.UTC), F1: 7, F2: "a", F3: new(uint32(0)), F4: "62"}, {F0: time.Date(2007, 3, 4, 5, 6, 7, 517735000, time.UTC), F1: -4, F2: "\\", F4: "A"}}), randStep([]Rand21V1{{F0: time.Date(2004, 3, 4, 5, 6, 7, 401285000, time.UTC), F1: 5, F2: "A", F3: new(uint32(0)), F4: "A", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 3})), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 8}))}, {F0: time.Date(1977, 3, 4, 5, 6, 7, 916140000, time.UTC), F1: -1, F2: "it's", F3: new(uint32(0)), F4: "a", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 0})), F6: new(uuid.UUID(uuid.NewV7()))}, {F0: time.Date(2031, 3, 4, 5, 6, 7, 514828000, time.UTC), F1: -2, F2: "ก ไก่", F3: new(uint32(0)), F4: "60", F6: new(uuid.UUID(uuid.NewV7())), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 7}))}}), randStep([]Rand21V2{{F0: time.Date(1984, 3, 4, 5, 6, 7, 238392000, time.UTC), F1: -9, F2: "", F3: new(uint32(0)), F4: "\\", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 3})), F6: new(uuid.UUID(uuid.NewV7())), F9: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 896833000, time.UTC)))}, {F0: time.Date(1975, 3, 4, 5, 6, 7, 115025000, time.UTC), F1: -7, F2: "a", F4: "a ", F6: new(uuid.UUID(uuid.NewV7())), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 9})), F9: new(time.Time(time.Date(1996, 3, 4, 5, 6, 7, 736862000, time.UTC)))}, {F0: time.Date(2026, 3, 4, 5, 6, 7, 823788000, time.UTC), F1: 7, F2: "a", F3: new(uint32(0)), F4: "ก ไก่", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 9})), F6: new(uuid.UUID(uuid.NewV7())), F8: new(int64(9223372036854775807)), F9: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 271145000, time.UTC)))}}), randStep([]Rand21V3{{F0: time.Date(1999, 3, 4, 5, 6, 7, 810307000, time.UTC), F1: 2, F2: "a ", F4: "a ", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 6})), F8: new(int64(9223372036854775807)), F9: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 577867000, time.UTC))), F10: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 515971000, time.UTC)))}, {F0: time.Date(2003, 3, 4, 5, 6, 7, 792193000, time.UTC), F1: 0, F2: "a ", F4: "it's", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 6})), F9: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 385755000, time.UTC))), F10: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 695037000, time.UTC)))}, {F0: time.Date(1992, 3, 4, 5, 6, 7, 47709000, time.UTC), F1: 8, F2: "a ", F4: "a", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 7})), F6: new(uuid.UUID(uuid.NewV7())), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 2})), F8: new(int64(0)), F10: new(time.Time(time.Date(2007, 3, 4, 5, 6, 7, 549908000, time.UTC)))}})},
	{randStep([]Rand22V0{{F0: -32768, F1: new(int64(-9223372036854775808))}, {F0: 32767, F1: new(int64(9223372036854775807))}, {F0: 0, F1: new(int64(5))}}), randStep([]Rand22V1{{F0: 32767, F2: -9223372036854775808, F3: new(orm.Date(orm.NewDate(1939, 2, 3))), F4: new(uint32(4294967295))}, {F0: 32767, F1: new(int64(0)), F2: -9223372036854775808, F3: new(orm.Date(orm.NewDate(1957, 2, 16)))}, {F0: 32767, F2: 0, F3: new(orm.Date(orm.NewDate(2096, 2, 2))), F4: new(uint32(4294967295))}}), randStep([]Rand22V2{{F0: -32768, F1: new(int64(0)), F2: -9223372036854775808, F4: new(uint32(4294967295)), F5: false, F6: -5, F7: new(uuid.UUID(uuid.NewV7())), F8: -2.25}, {F0: 0, F1: new(int64(5)), F2: 0, F4: new(uint32(4294967295)), F5: true, F6: -7, F7: new(uuid.UUID(uuid.NewV7())), F8: 1.5}, {F0: 0, F2: 9223372036854775807, F5: true, F6: -4, F8: 0}}), randStep([]Rand22V3{{F0: 0, F2: 9223372036854775807, F4: new(uint32(0)), F5: true, F6: -5, F7: new(uuid.UUID(uuid.NewV7())), F8: -2.25, F9: 0, F10: 0, F11: 4294967295}, {F0: 32767, F1: new(int64(9223372036854775807)), F2: 0, F5: false, F6: 2, F8: 0, F9: 0, F10: 5, F11: 4294967295}, {F0: 32767, F1: new(int64(-9223372036854775808)), F2: -9223372036854775808, F3: new(orm.Date(orm.NewDate(1996, 2, 10))), F5: false, F6: 0, F7: new(uuid.UUID(uuid.NewV7())), F8: -2.25, F9: 0, F10: 0, F11: 0}})},
	{randStep([]Rand23V0{{F0: 5, F1: orm.NewDate(1961, 2, 26), F2: time.Date(2011, 3, 4, 5, 6, 7, 545923000, time.UTC), F3: false}, {F0: 9223372036854775807, F1: orm.NewDate(1900, 2, 12), F2: time.Date(1978, 3, 4, 5, 6, 7, 735626000, time.UTC), F3: true}, {F0: 5, F1: orm.NewDate(2039, 2, 2), F2: time.Date(1984, 3, 4, 5, 6, 7, 606111000, time.UTC), F3: false, F4: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 101979000, time.UTC)))}}), randStep([]Rand23V1{{F0: 5, F1: orm.NewDate(2087, 2, 17), F2: time.Date(2036, 3, 4, 5, 6, 7, 783263000, time.UTC), F3: false, F5: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 26743000, time.UTC))), F6: new(time.Time(time.Date(1992, 3, 4, 5, 6, 7, 284670000, time.UTC))), F7: "it's"}, {F0: -9223372036854775808, F1: orm.NewDate(2029, 2, 20), F2: time.Date(2029, 3, 4, 5, 6, 7, 83033000, time.UTC), F3: true, F4: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 301669000, time.UTC))), F5: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 939557000, time.UTC))), F7: "a "}, {F0: -9223372036854775808, F1: orm.NewDate(2057, 2, 23), F2: time.Date(2020, 3, 4, 5, 6, 7, 682760000, time.UTC), F3: true, F4: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 190799000, time.UTC))), F5: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 482326000, time.UTC))), F7: ""}}), randStep([]Rand23V2{{F0: 5, F1: orm.NewDate(1944, 2, 2), F2: time.Date(1994, 3, 4, 5, 6, 7, 667552000, time.UTC), F3: true, F4: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 659958000, time.UTC))), F6: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 270446000, time.UTC))), F7: "A", F8: -3, F10: 0}, {F0: 0, F1: orm.NewDate(1981, 2, 27), F2: time.Date(1975, 3, 4, 5, 6, 7, 775112000, time.UTC), F3: true, F6: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 79959000, time.UTC))), F7: "ก ไก่", F8: -1, F9: new(uuid.UUID(uuid.NewV7())), F10: 32767, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: 9223372036854775807, F1: orm.NewDate(2028, 2, 15), F2: time.Date(1971, 3, 4, 5, 6, 7, 484250000, time.UTC), F3: false, F4: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 616157000, time.UTC))), F5: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 284767000, time.UTC))), F6: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 920966000, time.UTC))), F7: "a", F8: 0, F9: new(uuid.UUID(uuid.NewV7())), F10: 32767, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}}), randStep([]Rand23V3{{F0: 0, F1: orm.NewDate(1916, 2, 21), F2: time.Date(2006, 3, 4, 5, 6, 7, 485138000, time.UTC), F3: true, F5: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 661262000, time.UTC))), F7: "A", F8: -8, F10: 32767, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F12: 8, F13: 0}, {F0: 9223372036854775807, F1: orm.NewDate(2043, 2, 15), F2: time.Date(2037, 3, 4, 5, 6, 7, 90858000, time.UTC), F3: false, F5: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 275640000, time.UTC))), F7: "", F8: -3, F9: new(uuid.UUID(uuid.NewV7())), F10: 0, F12: -3, F13: 4294967295}, {F0: 5, F1: orm.NewDate(1981, 2, 12), F2: time.Date(1971, 3, 4, 5, 6, 7, 279487000, time.UTC), F3: false, F4: new(time.Time(time.Date(1987, 3, 4, 5, 6, 7, 185523000, time.UTC))), F5: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 797993000, time.UTC))), F6: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 357109000, time.UTC))), F7: "47", F8: -8, F10: 0, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F12: 9, F13: 0}})},
	{randStep([]Rand24V0{{F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F1: uuid.NewV7()}, {F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F1: uuid.NewV7()}, {F1: uuid.NewV7()}}), randStep([]Rand24V1{{F1: uuid.NewV7(), F2: new(bool(true)), F4: 5}, {F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F1: uuid.NewV7(), F3: new(int16(-32768)), F4: 5}, {F1: uuid.NewV7(), F2: new(bool(true)), F3: new(int16(0)), F4: 9223372036854775807, F5: new(bool(true))}}), randStep([]Rand24V2{{F1: uuid.NewV7(), F2: new(bool(false)), F3: new(int16(-32768)), F4: 5, F5: new(bool(false)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 6})), F9: 1}, {F1: uuid.NewV7(), F2: new(bool(true)), F3: new(int16(-32768)), F4: 9223372036854775807, F5: new(bool(true)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 5})), F8: new(bool(true)), F9: 2}, {F1: uuid.NewV7(), F2: new(bool(false)), F4: 9223372036854775807, F5: new(bool(false)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 5})), F7: new(uuid.UUID(uuid.NewV7())), F9: 1}}), randStep([]Rand24V3{{F1: uuid.NewV7(), F2: new(bool(true)), F3: new(int16(32767)), F4: 9223372036854775807, F7: new(uuid.UUID(uuid.NewV7())), F9: -3, F10: -3, F11: 4294967295, F12: "ก ไก่"}, {F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F1: uuid.NewV7(), F2: new(bool(true)), F3: new(int16(0)), F4: 0, F5: new(bool(false)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 4})), F7: new(uuid.UUID(uuid.NewV7())), F8: new(bool(true)), F9: 1, F10: 1, F11: 0, F12: "\\"}, {F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F1: uuid.NewV7(), F2: new(bool(true)), F4: -9223372036854775808, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 4})), F7: new(uuid.UUID(uuid.NewV7())), F9: 1, F10: 1, F11: 0, F12: ""}})},
	{randStep([]Rand25V0{{ID: uuid.NewV7(), F0: 2, F1: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 9})}, {ID: uuid.NewV7(), F0: 1, F2: orm.NewJSON(map[string]int{"a": 5})}, {ID: uuid.NewV7(), F0: -3, F1: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 0})}}), randStep([]Rand25V1{{ID: uuid.NewV7(), F0: -3, F1: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 2}), F3: 1, F4: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: -3, F1: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 5}), F3: -3, F5: new(orm.Date(orm.NewDate(1932, 2, 4)))}, {ID: uuid.NewV7(), F0: 2, F2: orm.NewJSON(map[string]int{"a": 7}), F3: 1, F5: new(orm.Date(orm.NewDate(1930, 2, 20)))}}), randStep([]Rand25V2{{ID: uuid.NewV7(), F0: 2, F2: orm.NewJSON(map[string]int{"a": 7}), F3: 1, F8: new(bool(true))}, {ID: uuid.NewV7(), F0: 2, F1: new(int16(-32768)), F2: orm.NewJSON(map[string]int{"a": 0}), F3: 1, F6: new(int32(3)), F7: new(orm.Date(orm.NewDate(1919, 2, 1))), F9: new(int64(0))}, {ID: uuid.NewV7(), F0: 2, F2: orm.NewJSON(map[string]int{"a": 5}), F3: 2, F4: new(uuid.UUID(uuid.NewV7())), F6: new(int32(4)), F9: new(int64(-9223372036854775808))}}), randStep([]Rand25V3{{ID: uuid.NewV7(), F0: -3, F2: orm.NewJSON(map[string]int{"a": 0}), F3: -3, F5: new(orm.Date(orm.NewDate(2068, 2, 26))), F6: new(int32(0)), F7: new(orm.Date(orm.NewDate(1905, 2, 22))), F9: new(int64(9223372036854775807)), F10: new(time.Time(time.Date(1971, 3, 4, 5, 6, 7, 413569000, time.UTC))), F11: 32767, F12: new(float64(1.5))}, {ID: uuid.NewV7(), F0: 2, F1: new(int16(32767)), F2: orm.NewJSON(map[string]int{"a": 0}), F3: 2, F4: new(uuid.UUID(uuid.NewV7())), F5: new(orm.Date(orm.NewDate(2009, 2, 27))), F6: new(int32(-5)), F9: new(int64(5)), F10: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 447925000, time.UTC))), F11: 32767, F12: new(float64(1e+300))}, {ID: uuid.NewV7(), F0: -3, F2: orm.NewJSON(map[string]int{"a": 6}), F3: 2, F4: new(uuid.UUID(uuid.NewV7())), F6: new(int32(-7)), F7: new(orm.Date(orm.NewDate(1967, 2, 18))), F8: new(bool(false)), F9: new(int64(0)), F11: 32767, F12: new(float64(-2.25))}})},
	{randStep([]Rand26V0{{F0: 32767, F1: 0}, {F0: 0, F1: 1.5}, {F0: -32768, F1: 1e+300}}), randStep([]Rand26V1{{F0: 0, F1: 0, F2: 4294967295}, {F0: -32768, F1: 1.5, F2: 4294967295}, {F0: -32768, F1: 1.5, F2: 0}}), randStep([]Rand26V2{{F0: -32768, F1: -2.25, F2: 4294967295}, {F0: -32768, F1: 1e+300, F2: 4294967295, F3: new(orm.Date(orm.NewDate(1914, 2, 23)))}, {F0: -32768, F1: 1e+300, F2: 4294967295, F3: new(orm.Date(orm.NewDate(1921, 2, 14)))}}), randStep([]Rand26V3{{F0: 32767, F1: -2.25, F2: 0, F3: new(orm.Date(orm.NewDate(1959, 2, 4))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F6: 5}, {F0: 32767, F1: -2.25, F2: 4294967295, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F6: 5}, {F0: -32768, F1: -2.25, F2: 0, F4: new(orm.Date(orm.NewDate(2067, 2, 12))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: -9223372036854775808}})},
	{randStep([]Rand27V0{{F0: orm.NewJSON(map[string]int{"a": 1}), F1: false}, {F0: orm.NewJSON(map[string]int{"a": 8}), F1: false}, {F0: orm.NewJSON(map[string]int{"a": 6}), F1: false}}), randStep([]Rand27V1{{F0: orm.NewJSON(map[string]int{"a": 7}), F1: true, F2: 0, F4: 9223372036854775807}, {F0: orm.NewJSON(map[string]int{"a": 1}), F1: true, F2: 0, F4: -9223372036854775808}, {F0: orm.NewJSON(map[string]int{"a": 3}), F1: true, F2: 0, F4: 0}}), randStep([]Rand27V2{{F0: orm.NewJSON(map[string]int{"a": 8}), F1: false, F2: 0, F3: new(float64(-2.25)), F4: -9223372036854775808, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: orm.NewJSON(map[string]int{"a": 0}), F1: false, F2: 4294967295, F3: new(float64(0)), F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {F0: orm.NewJSON(map[string]int{"a": 7}), F1: false, F2: 4294967295, F3: new(float64(1.5)), F4: -9223372036854775808, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}}), randStep([]Rand27V3{{F0: orm.NewJSON(map[string]int{"a": 8}), F1: false, F2: 0, F3: new(float64(-2.25)), F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F6: 1, F8: "96"}, {F0: orm.NewJSON(map[string]int{"a": 2}), F1: false, F2: 0, F3: new(float64(1.5)), F4: 9223372036854775807, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: 1, F7: new(uuid.UUID(uuid.NewV7())), F8: "A", F9: new(orm.Date(orm.NewDate(2013, 2, 21)))}, {F0: orm.NewJSON(map[string]int{"a": 6}), F1: true, F2: 0, F4: -9223372036854775808, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: 1, F8: "a"}})},
	{randStep([]Rand28V0{{F0: "\\", F1: 9223372036854775807, F2: false, F3: orm.TimeOfDay{Hour: 14, Microsecond: 5}}, {F0: "A", F1: 0, F2: true, F3: orm.TimeOfDay{Hour: 13, Microsecond: 8}}, {F0: "\\", F1: 5, F2: true, F3: orm.TimeOfDay{Hour: 8, Microsecond: 9}}}), randStep([]Rand28V1{{F0: "a", F1: 0, F2: false, F3: orm.TimeOfDay{Hour: 17, Microsecond: 4}, F4: 0, F5: 2, F6: new(time.Time(time.Date(2015, 3, 4, 5, 6, 7, 532207000, time.UTC))), F7: 1.5}, {F0: "a ", F1: 0, F2: false, F3: orm.TimeOfDay{Hour: 13, Microsecond: 9}, F4: 0, F5: 2, F7: 0}, {F0: "a ", F1: 9223372036854775807, F2: false, F3: orm.TimeOfDay{Hour: 17, Microsecond: 9}, F4: 0, F5: -3, F6: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 985413000, time.UTC))), F7: 1e+300}}), randStep([]Rand28V2{{F0: "A", F1: 5, F2: true, F3: orm.TimeOfDay{Hour: 2, Microsecond: 7}, F4: 4294967295, F5: 2, F6: new(time.Time(time.Date(2011, 3, 4, 5, 6, 7, 619832000, time.UTC))), F7: 1e+300, F8: -2.25}, {F0: "it's", F1: 9223372036854775807, F2: false, F3: orm.TimeOfDay{Hour: 17, Microsecond: 4}, F4: 4294967295, F5: 2, F6: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 560281000, time.UTC))), F7: 1e+300, F8: -2.25}, {F0: "a ", F1: 9223372036854775807, F2: false, F3: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F4: 0, F5: -3, F6: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 437719000, time.UTC))), F7: 0, F8: 1.5}}), randStep([]Rand28V3{{F0: "it's", F1: 9223372036854775807, F2: false, F3: orm.TimeOfDay{Hour: 9, Microsecond: 2}, F4: 0, F5: -3, F6: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 562713000, time.UTC))), F7: 1.5, F8: 1e+300, F9: 4294967295, F10: 1e+300, F11: false}, {F0: "", F1: -9223372036854775808, F2: false, F3: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F4: 4294967295, F5: 1, F6: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 849569000, time.UTC))), F7: -2.25, F8: 1e+300, F9: 4294967295, F10: 1.5, F11: true}, {F0: "", F1: 5, F2: true, F3: orm.TimeOfDay{Hour: 10, Microsecond: 7}, F4: 0, F5: -3, F6: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 257159000, time.UTC))), F7: -2.25, F8: 0, F9: 0, F10: 0, F11: true}})},
	{randStep([]Rand29V0{{ID: uuid.NewV7(), F1: new(string("x,y"))}, {ID: uuid.NewV7(), F0: new(uint32(4294967295)), F1: new(string("it's")), F2: new(time.Time(time.Date(1987, 3, 4, 5, 6, 7, 71421000, time.UTC)))}, {ID: uuid.NewV7(), F0: new(uint32(0)), F1: new(string("x,y")), F2: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 987626000, time.UTC)))}}), randStep([]Rand29V1{{ID: uuid.NewV7(), F0: new(uint32(0)), F2: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 524105000, time.UTC))), F3: "A", F4: 4294967295, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F6: -3}, {ID: uuid.NewV7(), F0: new(uint32(4294967295)), F2: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 949398000, time.UTC))), F3: "", F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: 1}, {ID: uuid.NewV7(), F1: new(string("it's")), F2: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 498342000, time.UTC))), F3: "a ", F4: 0, F6: -5}}), randStep([]Rand29V2{{ID: uuid.NewV7(), F1: new(string("it's")), F3: "a", F4: 0, F6: -3, F7: new(float64(1e+300)), F9: new(float64(1e+300))}, {ID: uuid.NewV7(), F0: new(uint32(4294967295)), F1: new(string("x,y")), F2: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 537140000, time.UTC))), F3: "ก ไก่", F4: 4294967295, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F6: -4, F7: new(float64(1e+300)), F9: new(float64(0))}, {ID: uuid.NewV7(), F0: new(uint32(4294967295)), F1: new(string("it's")), F3: "69", F4: 4294967295, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: 9, F7: new(float64(-2.25)), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}}), randStep([]Rand29V3{{ID: uuid.NewV7(), F1: new(string("x,y")), F2: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 288199000, time.UTC))), F3: "67", F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: 8, F7: new(float64(1.5)), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F9: new(float64(1e+300)), F10: 0, F11: new(uuid.UUID(uuid.NewV7())), F12: 32767, F13: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}, {ID: uuid.NewV7(), F0: new(uint32(4294967295)), F1: new(string("it's")), F3: "a", F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F6: 1, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F9: new(float64(1.5)), F10: 0, F11: new(uuid.UUID(uuid.NewV7())), F12: 32767, F13: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}, {ID: uuid.NewV7(), F1: new(string("x,y")), F2: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 999535000, time.UTC))), F3: "a", F4: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: 8, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F9: new(float64(0)), F10: 0, F11: new(uuid.UUID(uuid.NewV7())), F12: -32768, F13: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5})))}})},
	{randStep([]Rand30V0{{ID: uuid.NewV7(), F0: 9, F1: 1e+300}, {ID: uuid.NewV7(), F0: 8, F1: -2.25}, {ID: uuid.NewV7(), F0: 7, F1: 1e+300}}), randStep([]Rand30V1{{ID: uuid.NewV7(), F0: 2, F1: -2.25, F2: true, F3: new(bool(true))}, {ID: uuid.NewV7(), F0: 3, F1: -2.25, F2: false, F3: new(bool(false))}, {ID: uuid.NewV7(), F0: -1, F1: 1e+300, F2: false, F3: new(bool(false)), F4: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand30V2{{ID: uuid.NewV7(), F0: 7, F1: 1.5, F2: true, F3: new(bool(false)), F6: 0}, {ID: uuid.NewV7(), F0: 9, F1: 1.5, F2: false, F4: new(uuid.UUID(uuid.NewV7())), F6: 32767}, {ID: uuid.NewV7(), F0: 2, F1: -2.25, F2: false, F3: new(bool(false)), F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F6: -32768}}), randStep([]Rand30V3{{ID: uuid.NewV7(), F0: 3, F1: 1.5, F2: true, F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F6: -32768, F7: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: -8, F1: 0, F2: false, F3: new(bool(false)), F6: 0, F7: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: -2, F1: 1e+300, F2: false, F3: new(bool(true)), F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F6: 32767, F7: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand31V0{{F0: 4294967295, F1: new(string("it's"))}, {F0: 4294967295, F1: new(string("32"))}, {F0: 0}}), randStep([]Rand31V1{{F0: 4294967295, F1: new(string("71")), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F3: 1.5, F4: 32767}, {F0: 4294967295, F1: new(string("ก ไก่")), F3: -2.25, F4: 0}, {F0: 4294967295, F3: -2.25, F4: 0}}), randStep([]Rand31V2{{F0: 0, F1: new(string("A")), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F3: 1e+300, F4: 0, F6: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 745317000, time.UTC)))}, {F0: 4294967295, F1: new(string("a")), F3: 1.5, F4: -32768, F7: new(string("a"))}, {F0: 4294967295, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F3: 1.5, F4: 32767, F5: new(float64(0)), F6: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 316985000, time.UTC))), F7: new(string("b"))}}), randStep([]Rand31V3{{F0: 4294967295, F3: 1.5, F4: -32768, F5: new(float64(-2.25)), F6: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 399798000, time.UTC))), F10: false, F11: new(uuid.UUID(uuid.NewV7()))}, {F0: 4294967295, F3: 1e+300, F4: -32768, F5: new(float64(0)), F7: new(string("b")), F10: false, F11: new(uuid.UUID(uuid.NewV7())), F12: new(int64(5))}, {F0: 4294967295, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F3: 0, F4: -32768, F7: new(string("b")), F9: new(uuid.UUID(uuid.NewV7())), F10: false, F12: new(int64(0))}})},
	{randStep([]Rand32V0{{Ka: "k0", Kb: 1, F0: -32768, F2: "1", F3: false}, {Ka: "k0", Kb: 2, F0: -32768, F1: new(string("\\")), F2: "A", F3: true}, {Ka: "k0", Kb: 3, F0: -32768, F2: "65", F3: true}}), randStep([]Rand32V1{{Ka: "k1", Kb: 1, F0: -32768, F1: new(string("")), F2: "a", F3: false, F4: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 698454000, time.UTC)))}, {Ka: "k1", Kb: 2, F0: 32767, F2: "\\", F3: true}, {Ka: "k1", Kb: 3, F0: -32768, F1: new(string("")), F2: "21", F3: false}}), randStep([]Rand32V2{{Ka: "k2", Kb: 1, F0: -32768, F1: new(string("\\")), F2: "", F3: true, F4: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 393224000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7())), F6: 1, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {Ka: "k2", Kb: 2, F0: -32768, F2: "11", F3: true, F4: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 558380000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7())), F6: -3, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {Ka: "k2", Kb: 3, F0: 0, F2: "ก ไก่", F3: false, F4: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 345252000, time.UTC))), F6: 2}}), randStep([]Rand32V3{{Ka: "k3", Kb: 1, F0: 32767, F1: new(string("a")), F2: "it's", F3: false, F4: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 498859000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7())), F6: 1, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 728148000, time.UTC))), F9: 5, F10: new(orm.Date(orm.NewDate(2081, 2, 23)))}, {Ka: "k3", Kb: 2, F0: -32768, F2: "\\", F3: true, F4: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 858514000, time.UTC))), F5: new(uuid.UUID(uuid.NewV7())), F6: -3, F8: new(time.Time(time.Date(2011, 3, 4, 5, 6, 7, 637309000, time.UTC))), F9: 5, F10: new(orm.Date(orm.NewDate(2070, 2, 18)))}, {Ka: "k3", Kb: 3, F0: 32767, F1: new(string("it's")), F2: "a ", F3: true, F4: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 869534000, time.UTC))), F6: 2, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F8: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 762745000, time.UTC))), F9: -9223372036854775808, F10: new(orm.Date(orm.NewDate(1984, 2, 7)))}})},
	{randStep([]Rand33V0{{F1: []byte{0, 255, 122}}, {F1: []byte{0, 255, 77}}, {F0: new(float64(1e+300)), F1: []byte{0, 255, 69}}}), randStep([]Rand33V1{{F0: new(float64(0)), F1: []byte{0, 255, 90}, F3: new(float64(1.5))}, {F1: []byte{0, 255, 242}, F3: new(float64(1.5))}, {F0: new(float64(1e+300)), F1: []byte{0, 255, 188}}}), randStep([]Rand33V2{{F1: []byte{0, 255, 182}, F3: new(float64(1.5)), F4: "\\", F5: "a", F6: false}, {F1: []byte{0, 255, 4}, F3: new(float64(1e+300)), F4: "it's", F5: "", F6: true}, {F0: new(float64(1e+300)), F1: []byte{0, 255, 77}, F3: new(float64(1.5)), F4: "", F5: "", F6: false}}), randStep([]Rand33V3{{F0: new(float64(0)), F1: []byte{0, 255, 143}, F4: "62", F5: "ก ไก่", F6: false, F7: new(int32(-7))}, {F0: new(float64(1.5)), F1: []byte{0, 255, 140}, F3: new(float64(1.5)), F4: "ก ไก่", F5: "it's", F6: true, F7: new(int32(4))}, {F0: new(float64(-2.25)), F1: []byte{0, 255, 101}, F3: new(float64(1e+300)), F4: "", F5: "a ", F6: false}})},
	{randStep([]Rand34V0{{Ka: "k0", Kb: 1, F0: []byte{0, 255, 227}, F1: -2.25}, {Ka: "k0", Kb: 2, F0: []byte{0, 255, 150}, F1: 0}, {Ka: "k0", Kb: 3, F0: []byte{0, 255, 66}, F1: 1e+300}}), randStep([]Rand34V1{{Ka: "k1", Kb: 1, F0: []byte{0, 255, 242}, F1: 1.5, F2: "b", F3: -4}, {Ka: "k1", Kb: 2, F0: []byte{0, 255, 219}, F1: 1.5, F2: "b", F3: -7}, {Ka: "k1", Kb: 3, F0: []byte{0, 255, 188}, F1: 1e+300, F2: "b", F3: -2}}), randStep([]Rand34V2{{Ka: "k2", Kb: 1, F0: []byte{0, 255, 175}, F1: 1.5, F2: "a", F3: -3}, {Ka: "k2", Kb: 2, F0: []byte{0, 255, 161}, F1: 1.5, F2: "b", F3: 8}, {Ka: "k2", Kb: 3, F0: []byte{0, 255, 179}, F1: -2.25, F2: "b", F3: 9}}), randStep([]Rand34V3{{Ka: "k3", Kb: 1, F0: []byte{0, 255, 204}, F1: 0, F2: "a", F3: -9, F4: new(uuid.UUID(uuid.NewV7())), F5: 0}, {Ka: "k3", Kb: 2, F0: []byte{0, 255, 39}, F1: -2.25, F2: "a", F3: -4, F4: new(uuid.UUID(uuid.NewV7())), F5: 4294967295}, {Ka: "k3", Kb: 3, F0: []byte{0, 255, 64}, F1: 1e+300, F2: "a", F3: 7, F5: 0}})},
	{randStep([]Rand35V0{{F0: 2, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 2}))}, {F0: 1}, {F0: 2, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 2}))}}), randStep([]Rand35V1{{F0: -3, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F3: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 680376000, time.UTC))), F4: false}, {F0: -3, F4: false, F5: new(uuid.UUID(uuid.NewV7()))}, {F0: 2, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F4: false}}), randStep([]Rand35V2{{F0: 1, F3: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 929492000, time.UTC))), F4: false, F5: new(uuid.UUID(uuid.NewV7())), F6: new(bool(true)), F7: 0, F8: true, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 4}))}, {F0: 1, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 1})), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F3: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 497552000, time.UTC))), F4: false, F7: 0, F8: false, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 4}))}, {F0: -3, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F3: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 736089000, time.UTC))), F4: true, F6: new(bool(true)), F7: 4294967295, F8: true, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 3}))}}), randStep([]Rand35V3{{F0: 1, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F4: false, F6: new(bool(false)), F7: 4294967295, F8: true, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 5})), F10: 2, F12: new(int64(0)), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 7}))}, {F0: 1, F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F4: true, F5: new(uuid.UUID(uuid.NewV7())), F7: 4294967295, F8: true, F10: 2, F11: new(int32(7)), F12: new(int64(0)), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 8}))}, {F0: 1, F3: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 207792000, time.UTC))), F4: true, F5: new(uuid.UUID(uuid.NewV7())), F6: new(bool(false)), F7: 0, F8: false, F10: 1, F11: new(int32(-9)), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 4}))}})},
	{randStep([]Rand36V0{{F0: -9223372036854775808, F1: new(int16(2)), F2: orm.TimeOfDay{Hour: 13, Microsecond: 7}}, {F0: 9223372036854775807, F1: new(int16(1)), F2: orm.TimeOfDay{Hour: 23, Microsecond: 7}}, {F0: 0, F1: new(int16(-3)), F2: orm.TimeOfDay{Hour: 17, Microsecond: 1}}}), randStep([]Rand36V1{{F0: 9223372036854775807, F1: new(int16(-3)), F2: orm.TimeOfDay{Hour: 11, Microsecond: 1}, F4: new(int64(-9223372036854775808))}, {F0: 0, F1: new(int16(1)), F2: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F3: new(bool(true)), F4: new(int64(9223372036854775807))}, {F0: -9223372036854775808, F1: new(int16(2)), F2: orm.TimeOfDay{Hour: 11, Microsecond: 6}, F3: new(bool(true))}}), randStep([]Rand36V2{{F0: 5, F1: new(int16(1)), F2: orm.TimeOfDay{Hour: 19, Microsecond: 8}, F3: new(bool(false)), F4: new(int64(0)), F6: 9223372036854775807}, {F0: -9223372036854775808, F2: orm.TimeOfDay{Hour: 18, Microsecond: 0}, F3: new(bool(false)), F4: new(int64(5)), F6: 5}, {F0: -9223372036854775808, F1: new(int16(-3)), F2: orm.TimeOfDay{Hour: 18, Microsecond: 3}, F3: new(bool(false)), F4: new(int64(5)), F5: new(bool(true)), F6: -9223372036854775808}}), randStep([]Rand36V3{{F0: 9223372036854775807, F1: new(int16(1)), F2: orm.TimeOfDay{Hour: 20, Microsecond: 0}, F3: new(bool(true)), F4: new(int64(-9223372036854775808)), F5: new(bool(false)), F6: 0, F8: true, F9: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 489346000, time.UTC)))}, {F0: 5, F2: orm.TimeOfDay{Hour: 12, Microsecond: 5}, F3: new(bool(false)), F4: new(int64(9223372036854775807)), F5: new(bool(false)), F6: 9223372036854775807, F7: new(int32(2)), F8: true, F9: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 404296000, time.UTC))), F10: new(orm.Date(orm.NewDate(2061, 2, 9)))}, {F0: -9223372036854775808, F2: orm.TimeOfDay{Hour: 21, Microsecond: 5}, F4: new(int64(9223372036854775807)), F6: 5, F7: new(int32(6)), F8: false, F9: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 250671000, time.UTC)))}})},
	{randStep([]Rand37V0{{ID: uuid.NewV7(), F0: true, F2: orm.NewDate(1936, 2, 7)}, {ID: uuid.NewV7(), F0: false, F2: orm.NewDate(2083, 2, 5)}, {ID: uuid.NewV7(), F0: true, F2: orm.NewDate(2011, 2, 1)}}), randStep([]Rand37V1{{ID: uuid.NewV7(), F0: false, F1: new(orm.Date(orm.NewDate(2019, 2, 25))), F2: orm.NewDate(2048, 2, 13), F4: new(int64(-9223372036854775808)), F5: -32768}, {ID: uuid.NewV7(), F0: true, F2: orm.NewDate(2023, 2, 27), F4: new(int64(5)), F5: -32768}, {ID: uuid.NewV7(), F0: false, F1: new(orm.Date(orm.NewDate(1957, 2, 4))), F2: orm.NewDate(1919, 2, 26), F3: new(int16(-32768)), F4: new(int64(5)), F5: 0}}), randStep([]Rand37V2{{ID: uuid.NewV7(), F0: false, F1: new(orm.Date(orm.NewDate(1913, 2, 12))), F2: orm.NewDate(2039, 2, 19), F3: new(int16(32767)), F4: new(int64(5)), F5: 0, F6: 5, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}, {ID: uuid.NewV7(), F0: true, F1: new(orm.Date(orm.NewDate(1949, 2, 1))), F2: orm.NewDate(1915, 2, 7), F3: new(int16(0)), F4: new(int64(0)), F5: 32767, F6: -9223372036854775808}, {ID: uuid.NewV7(), F0: true, F1: new(orm.Date(orm.NewDate(1951, 2, 25))), F2: orm.NewDate(2019, 2, 8), F3: new(int16(32767)), F4: new(int64(0)), F5: 32767, F6: 5, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}}), randStep([]Rand37V3{{ID: uuid.NewV7(), F0: true, F2: orm.NewDate(2080, 2, 11), F3: new(int16(32767)), F4: new(int64(5)), F5: 32767, F6: 0, F8: 4294967295}, {ID: uuid.NewV7(), F0: false, F1: new(orm.Date(orm.NewDate(2059, 2, 25))), F2: orm.NewDate(2087, 2, 6), F4: new(int64(-9223372036854775808)), F5: -32768, F6: 9223372036854775807, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F8: 0, F9: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 932443000, time.UTC)))}, {ID: uuid.NewV7(), F0: true, F2: orm.NewDate(1996, 2, 25), F4: new(int64(9223372036854775807)), F5: 0, F6: -9223372036854775808, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F8: 4294967295, F9: new(time.Time(time.Date(2037, 3, 4, 5, 6, 7, 4036000, time.UTC)))}})},
	{randStep([]Rand38V0{{Ka: "k0", Kb: 1, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 3})), F1: new(time.Time(time.Date(2016, 3, 4, 5, 6, 7, 348922000, time.UTC))), F2: 4294967295}, {Ka: "k0", Kb: 2, F2: 0}, {Ka: "k0", Kb: 3, F1: new(time.Time(time.Date(2011, 3, 4, 5, 6, 7, 42282000, time.UTC))), F2: 4294967295}}), randStep([]Rand38V1{{Ka: "k1", Kb: 1, F1: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 539350000, time.UTC))), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 9})), F4: -2.25}, {Ka: "k1", Kb: 2, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 9})), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 0})), F4: -2.25, F5: new(int32(-1)), F6: new(int32(6))}, {Ka: "k1", Kb: 3, F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 3})), F4: 1.5}}), randStep([]Rand38V2{{Ka: "k2", Kb: 1, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 0})), F4: 1.5, F5: new(int32(7)), F7: new(orm.Date(orm.NewDate(1974, 2, 14))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}, {Ka: "k2", Kb: 2, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 3})), F1: new(time.Time(time.Date(1996, 3, 4, 5, 6, 7, 539129000, time.UTC))), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 6})), F4: 1e+300, F5: new(int32(8)), F7: new(orm.Date(orm.NewDate(2072, 2, 27))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {Ka: "k2", Kb: 3, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 7})), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 7})), F4: 1e+300, F6: new(int32(4)), F7: new(orm.Date(orm.NewDate(1908, 2, 13))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}}), randStep([]Rand38V3{{Ka: "k3", Kb: 1, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 0})), F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 8})), F4: 0, F5: new(int32(-5)), F7: new(orm.Date(orm.NewDate(1982, 2, 11))), F9: 0, F10: 0}, {Ka: "k3", Kb: 2, F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 2})), F2: 4294967295, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 3})), F4: 1.5, F6: new(int32(9)), F7: new(orm.Date(orm.NewDate(2014, 2, 20))), F9: 1.5, F10: 0}, {Ka: "k3", Kb: 3, F2: 0, F4: 0, F7: new(orm.Date(orm.NewDate(2028, 2, 24))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F9: 1e+300, F10: 4294967295}})},
	{randStep([]Rand39V0{{F0: 2, F1: orm.NewJSON(map[string]int{"a": 5}), F2: new(float64(-2.25)), F3: 5}, {F0: 1, F1: orm.NewJSON(map[string]int{"a": 8}), F2: new(float64(1.5)), F3: -9223372036854775808}, {F0: 1, F1: orm.NewJSON(map[string]int{"a": 0}), F2: new(float64(0)), F3: 0}}), randStep([]Rand39V1{{F0: 1, F1: orm.NewJSON(map[string]int{"a": 5}), F2: new(float64(-2.25)), F3: 0, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 8})), F5: new(int64(-9223372036854775808))}, {F0: 1, F1: orm.NewJSON(map[string]int{"a": 0}), F3: 5, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 8})), F5: new(int64(9223372036854775807)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 4})), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: 2, F1: orm.NewJSON(map[string]int{"a": 8}), F2: new(float64(1e+300)), F3: -9223372036854775808, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 3})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 9})), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}}), randStep([]Rand39V2{{F0: 1, F1: orm.NewJSON(map[string]int{"a": 3}), F2: new(float64(1.5)), F3: 9223372036854775807, F5: new(int64(-9223372036854775808)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 0})), F8: 0}, {F0: 2, F1: orm.NewJSON(map[string]int{"a": 7}), F3: -9223372036854775808, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F8: 0}, {F0: 2, F1: orm.NewJSON(map[string]int{"a": 5}), F3: 9223372036854775807, F5: new(int64(5)), F8: 4294967295, F10: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 293892000, time.UTC)))}}), randStep([]Rand39V3{{F0: 2, F1: orm.NewJSON(map[string]int{"a": 5}), F3: -9223372036854775808, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 4})), F8: 4294967295, F9: new(int64(9223372036854775807)), F10: new(time.Time(time.Date(2031, 3, 4, 5, 6, 7, 217277000, time.UTC))), F12: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 177783000, time.UTC)))}, {F0: 1, F1: orm.NewJSON(map[string]int{"a": 6}), F2: new(float64(-2.25)), F3: 9223372036854775807, F5: new(int64(0)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F8: 4294967295, F9: new(int64(0)), F11: new(orm.Date(orm.NewDate(1933, 2, 24)))}, {F0: -3, F1: orm.NewJSON(map[string]int{"a": 8}), F3: 9223372036854775807, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 8})), F5: new(int64(5)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 8})), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F8: 4294967295, F9: new(int64(0)), F11: new(orm.Date(orm.NewDate(2044, 2, 27))), F12: new(time.Time(time.Date(1996, 3, 4, 5, 6, 7, 806843000, time.UTC)))}})},
	{randStep([]Rand40V0{{Ka: "k0", Kb: 1, F0: new(int32(-3)), F1: new(int32(1)), F2: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k0", Kb: 2, F1: new(int32(1)), F2: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k0", Kb: 3, F0: new(int32(2)), F1: new(int32(2)), F2: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand40V1{{Ka: "k1", Kb: 1, F0: new(int32(3)), F1: new(int32(-3)), F3: new(uuid.UUID(uuid.NewV7())), F4: true, F5: -2.25}, {Ka: "k1", Kb: 2, F0: new(int32(-4)), F1: new(int32(1)), F2: new(uuid.UUID(uuid.NewV7())), F3: new(uuid.UUID(uuid.NewV7())), F4: true, F5: 1.5, F6: new(int16(32767))}, {Ka: "k1", Kb: 3, F0: new(int32(3)), F2: new(uuid.UUID(uuid.NewV7())), F4: true, F5: 0}}), randStep([]Rand40V2{{Ka: "k2", Kb: 1, F0: new(int32(-2)), F1: new(int32(-3)), F4: true, F5: 1.5, F7: new(time.Time(time.Date(1999, 3, 4, 5, 6, 7, 952107000, time.UTC))), F8: -9223372036854775808, F9: 5, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 7}))}, {Ka: "k2", Kb: 2, F0: new(int32(-5)), F2: new(uuid.UUID(uuid.NewV7())), F4: false, F5: -2.25, F8: 0, F9: 9223372036854775807, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 0}))}, {Ka: "k2", Kb: 3, F2: new(uuid.UUID(uuid.NewV7())), F3: new(uuid.UUID(uuid.NewV7())), F4: false, F5: -2.25, F7: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 72414000, time.UTC))), F8: -9223372036854775808, F9: 9223372036854775807, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 5}))}}), randStep([]Rand40V3{{Ka: "k3", Kb: 1, F0: new(int32(-7)), F1: new(int32(-3)), F3: new(uuid.UUID(uuid.NewV7())), F4: false, F5: -2.25, F6: new(int16(32767)), F8: 0, F9: -9223372036854775808, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 6})), F11: 8, F12: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 9}))}, {Ka: "k3", Kb: 2, F0: new(int32(-6)), F1: new(int32(-3)), F2: new(uuid.UUID(uuid.NewV7())), F4: true, F5: 0, F7: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 922036000, time.UTC))), F8: 0, F9: 0, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 1})), F11: -6}, {Ka: "k3", Kb: 3, F0: new(int32(2)), F1: new(int32(-3)), F2: new(uuid.UUID(uuid.NewV7())), F3: new(uuid.UUID(uuid.NewV7())), F4: true, F5: 1e+300, F6: new(int16(32767)), F7: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 657604000, time.UTC))), F8: 5, F9: 0, F11: -2, F12: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 9}))}})},
	{randStep([]Rand41V0{{Ka: "k0", Kb: 1, F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 18, Microsecond: 2}}, {Ka: "k0", Kb: 2, F0: new(int64(-9223372036854775808)), F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 18, Microsecond: 2}, F4: new(string("x,y"))}, {Ka: "k0", Kb: 3, F0: new(int64(5)), F1: uuid.NewV7(), F2: 0, F3: orm.TimeOfDay{Hour: 11, Microsecond: 3}, F4: new(string("it's"))}}), randStep([]Rand41V1{{Ka: "k1", Kb: 1, F0: new(int64(5)), F1: uuid.NewV7(), F2: 0, F3: orm.TimeOfDay{Hour: 23, Microsecond: 7}, F4: new(string("x,y")), F5: new(int16(-3)), F6: new(int64(-9223372036854775808)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F8: new(int16(-32768))}, {Ka: "k1", Kb: 2, F0: new(int64(9223372036854775807)), F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 8, Microsecond: 3}, F4: new(string("x,y")), F5: new(int16(-3)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: new(int16(-32768))}, {Ka: "k1", Kb: 3, F0: new(int64(0)), F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 8, Microsecond: 4}, F4: new(string("it's")), F5: new(int16(1)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: new(int16(32767))}}), randStep([]Rand41V2{{Ka: "k2", Kb: 1, F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 8, Microsecond: 5}, F4: new(string("it's")), F5: new(int16(-3)), F6: new(int64(9223372036854775807)), F8: new(int16(0)), F9: new(uuid.UUID(uuid.NewV7())), F10: "a", F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}, {Ka: "k2", Kb: 2, F1: uuid.NewV7(), F2: 0, F3: orm.TimeOfDay{Hour: 18, Microsecond: 7}, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F8: new(int16(-32768)), F9: new(uuid.UUID(uuid.NewV7())), F10: "a", F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {Ka: "k2", Kb: 3, F0: new(int64(5)), F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 22, Microsecond: 7}, F6: new(int64(-9223372036854775808)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F9: new(uuid.UUID(uuid.NewV7())), F10: "a "}}), randStep([]Rand41V3{{Ka: "k3", Kb: 1, F1: uuid.NewV7(), F2: 4294967295, F3: orm.TimeOfDay{Hour: 21, Microsecond: 1}, F5: new(int16(2)), F8: new(int16(0)), F9: new(uuid.UUID(uuid.NewV7())), F10: "\\", F12: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 473460000, time.UTC))), F13: 9223372036854775807}, {Ka: "k3", Kb: 2, F0: new(int64(9223372036854775807)), F1: uuid.NewV7(), F2: 0, F3: orm.TimeOfDay{Hour: 21, Microsecond: 6}, F4: new(string("x,y")), F5: new(int16(-3)), F6: new(int64(9223372036854775807)), F8: new(int16(-32768)), F10: "\\", F12: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 665466000, time.UTC))), F13: 9223372036854775807}, {Ka: "k3", Kb: 3, F0: new(int64(5)), F1: uuid.NewV7(), F2: 0, F3: orm.TimeOfDay{Hour: 13, Microsecond: 8}, F5: new(int16(1)), F6: new(int64(-9223372036854775808)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F8: new(int16(0)), F9: new(uuid.UUID(uuid.NewV7())), F10: "ก ไก่", F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F12: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 118028000, time.UTC))), F13: 5}})},
	{randStep([]Rand42V0{{Ka: "k0", Kb: 1, F0: 2, F1: true, F2: -2.25}, {Ka: "k0", Kb: 2, F0: 4, F1: false, F2: 1e+300}, {Ka: "k0", Kb: 3, F0: 3, F1: false, F2: 1.5}}), randStep([]Rand42V1{{Ka: "k1", Kb: 1, F0: 1, F1: false, F2: -2.25, F3: true}, {Ka: "k1", Kb: 2, F0: -1, F1: true, F2: 1.5, F3: true}, {Ka: "k1", Kb: 3, F0: 9, F1: true, F2: 0, F3: false}}), randStep([]Rand42V2{{Ka: "k2", Kb: 1, F0: -3, F1: false, F2: 1e+300, F3: true}, {Ka: "k2", Kb: 2, F0: 4, F1: true, F2: 1e+300, F3: false, F4: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 162305000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 8}))}, {Ka: "k2", Kb: 3, F0: -2, F1: false, F2: 1.5, F3: false, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 4}))}}), randStep([]Rand42V3{{Ka: "k3", Kb: 1, F0: -8, F1: false, F2: 1.5, F3: false, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 9})), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 8})), F8: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 551072000, time.UTC)))}, {Ka: "k3", Kb: 2, F0: -5, F1: true, F2: 1.5, F3: true, F6: new(float64(-2.25)), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 0})), F8: new(time.Time(time.Date(1978, 3, 4, 5, 6, 7, 588198000, time.UTC)))}, {Ka: "k3", Kb: 3, F0: 7, F1: true, F2: 1e+300, F3: false, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 6})), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 2})), F8: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 956489000, time.UTC))), F9: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand43V0{{ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1954, 2, 7)}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2031, 2, 15)}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2035, 2, 7)}}), randStep([]Rand43V1{{ID: uuid.NewV7(), F0: -32768, F1: orm.NewDate(2041, 2, 3), F2: 0, F3: 1.5}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1977, 2, 27), F2: 9223372036854775807, F3: 1e+300}, {ID: uuid.NewV7(), F0: -32768, F1: orm.NewDate(2032, 2, 20), F2: 5, F3: 1.5}}), randStep([]Rand43V2{{ID: uuid.NewV7(), F0: 32767, F1: orm.NewDate(2008, 2, 10), F2: 9223372036854775807, F3: 1.5, F4: true}, {ID: uuid.NewV7(), F0: 32767, F1: orm.NewDate(1939, 2, 6), F2: 5, F3: 1e+300, F4: false}, {ID: uuid.NewV7(), F0: -32768, F1: orm.NewDate(1970, 2, 26), F2: 5, F3: -2.25, F4: true}}), randStep([]Rand43V3{{ID: uuid.NewV7(), F0: -32768, F1: orm.NewDate(2054, 2, 28), F2: 9223372036854775807, F3: 0, F4: true, F5: new(orm.Date(orm.NewDate(2068, 2, 20))), F6: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2018, 2, 25), F2: -9223372036854775808, F3: 0, F4: false, F5: new(orm.Date(orm.NewDate(1917, 2, 14))), F6: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2000, 2, 4), F2: 0, F3: -2.25, F4: true}})},
	{randStep([]Rand44V0{{Ka: "k0", Kb: 1, F0: []byte{0, 255, 108}, F1: []byte{0, 255, 57}, F2: 0, F3: 1e+300, F4: orm.TimeOfDay{Hour: 16, Microsecond: 7}}, {Ka: "k0", Kb: 2, F0: []byte{0, 255, 97}, F1: []byte{0, 255, 119}, F2: 0, F3: 1e+300, F4: orm.TimeOfDay{Hour: 12, Microsecond: 7}}, {Ka: "k0", Kb: 3, F0: []byte{0, 255, 246}, F1: []byte{0, 255, 47}, F2: 0, F3: 0, F4: orm.TimeOfDay{Hour: 11, Microsecond: 5}}}), randStep([]Rand44V1{{Ka: "k1", Kb: 1, F0: []byte{0, 255, 221}, F1: []byte{0, 255, 111}, F2: 0, F3: 1.5, F4: orm.TimeOfDay{Hour: 20, Microsecond: 0}, F5: 4294967295, F6: 0}, {Ka: "k1", Kb: 2, F0: []byte{0, 255, 212}, F1: []byte{0, 255, 142}, F2: 0, F3: -2.25, F4: orm.TimeOfDay{Hour: 12, Microsecond: 4}, F5: 0, F6: 4294967295}, {Ka: "k1", Kb: 3, F0: []byte{0, 255, 105}, F1: []byte{0, 255, 67}, F2: 0, F3: 1e+300, F4: orm.TimeOfDay{Hour: 13, Microsecond: 0}, F5: 0, F6: 0}}), randStep([]Rand44V2{{Ka: "k2", Kb: 1, F0: []byte{0, 255, 84}, F1: []byte{0, 255, 16}, F2: 4294967295, F3: 1.5, F4: orm.TimeOfDay{Hour: 21, Microsecond: 5}, F5: 0, F6: 4294967295, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {Ka: "k2", Kb: 2, F0: []byte{0, 255, 163}, F1: []byte{0, 255, 200}, F2: 4294967295, F3: 1.5, F4: orm.TimeOfDay{Hour: 8, Microsecond: 3}, F5: 0, F6: 4294967295, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 6})), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}, {Ka: "k2", Kb: 3, F0: []byte{0, 255, 207}, F1: []byte{0, 255, 143}, F2: 0, F3: 0, F4: orm.TimeOfDay{Hour: 8, Microsecond: 8}, F5: 0, F6: 0, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 3})), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}}), randStep([]Rand44V3{{Ka: "k3", Kb: 1, F0: []byte{0, 255, 114}, F1: []byte{0, 255, 153}, F2: 0, F3: 1e+300, F4: orm.TimeOfDay{Hour: 23, Microsecond: 8}, F5: 4294967295, F6: 0, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 0}))}, {Ka: "k3", Kb: 2, F0: []byte{0, 255, 223}, F1: []byte{0, 255, 155}, F2: 0, F3: -2.25, F4: orm.TimeOfDay{Hour: 0, Microsecond: 6}, F5: 0, F6: 0, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 4}))}, {Ka: "k3", Kb: 3, F0: []byte{0, 255, 25}, F1: []byte{0, 255, 28}, F2: 0, F3: 1.5, F4: orm.TimeOfDay{Hour: 0, Microsecond: 4}, F5: 0, F6: 4294967295, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 2}))}})},
	{randStep([]Rand45V0{{F0: orm.TimeOfDay{Hour: 5, Microsecond: 4}, F1: orm.NewDate(2078, 2, 17), F2: new(float64(1e+300))}, {F0: orm.TimeOfDay{Hour: 23, Microsecond: 0}, F1: orm.NewDate(2065, 2, 21), F2: new(float64(0))}, {F0: orm.TimeOfDay{Hour: 2, Microsecond: 6}, F1: orm.NewDate(2049, 2, 8), F2: new(float64(1e+300))}}), randStep([]Rand45V1{{F0: orm.TimeOfDay{Hour: 16, Microsecond: 9}, F1: orm.NewDate(1946, 2, 9), F3: true, F4: 1}, {F0: orm.TimeOfDay{Hour: 15, Microsecond: 9}, F1: orm.NewDate(1984, 2, 28), F2: new(float64(1e+300)), F3: false, F4: 2}, {F0: orm.TimeOfDay{Hour: 22, Microsecond: 5}, F1: orm.NewDate(1985, 2, 20), F3: true, F4: 1}}), randStep([]Rand45V2{{F0: orm.TimeOfDay{Hour: 5, Microsecond: 4}, F1: orm.NewDate(1986, 2, 19), F3: true, F4: 1, F6: 1, F7: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 384245000, time.UTC)))}, {F0: orm.TimeOfDay{Hour: 16, Microsecond: 4}, F1: orm.NewDate(1956, 2, 21), F2: new(float64(-2.25)), F3: false, F4: -3, F6: 5, F7: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 181265000, time.UTC)))}, {F0: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F1: orm.NewDate(2033, 2, 2), F2: new(float64(0)), F3: false, F4: 1, F6: 6, F7: new(time.Time(time.Date(1983, 3, 4, 5, 6, 7, 780280000, time.UTC)))}}), randStep([]Rand45V3{{F0: orm.TimeOfDay{Hour: 9, Microsecond: 0}, F1: orm.NewDate(1977, 2, 27), F2: new(float64(-2.25)), F3: false, F4: 1, F6: -4, F7: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 432152000, time.UTC))), F8: "a", F9: new(int16(0))}, {F0: orm.TimeOfDay{Hour: 6, Microsecond: 2}, F1: orm.NewDate(1912, 2, 12), F2: new(float64(1.5)), F3: true, F4: 1, F6: -6, F8: "A"}, {F0: orm.TimeOfDay{Hour: 22, Microsecond: 0}, F1: orm.NewDate(2045, 2, 10), F2: new(float64(-2.25)), F3: true, F4: 2, F6: 2, F8: "it's", F9: new(int16(-32768))}})},
	{randStep([]Rand46V0{{F0: orm.TimeOfDay{Hour: 11, Microsecond: 1}, F2: time.Date(1985, 3, 4, 5, 6, 7, 955216000, time.UTC), F3: -32768}, {F0: orm.TimeOfDay{Hour: 20, Microsecond: 0}, F2: time.Date(2010, 3, 4, 5, 6, 7, 320760000, time.UTC), F3: 32767}, {F0: orm.TimeOfDay{Hour: 8, Microsecond: 2}, F1: new(orm.Date(orm.NewDate(1901, 2, 3))), F2: time.Date(2027, 3, 4, 5, 6, 7, 141329000, time.UTC), F3: -32768}}), randStep([]Rand46V1{{F0: orm.TimeOfDay{Hour: 17, Microsecond: 0}, F1: new(orm.Date(orm.NewDate(2099, 2, 28))), F2: time.Date(2037, 3, 4, 5, 6, 7, 32321000, time.UTC), F3: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F6: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 688960000, time.UTC))), F7: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 481552000, time.UTC)))}, {F0: orm.TimeOfDay{Hour: 19, Microsecond: 0}, F1: new(orm.Date(orm.NewDate(1905, 2, 19))), F2: time.Date(2029, 3, 4, 5, 6, 7, 163280000, time.UTC), F3: 0, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F6: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 471318000, time.UTC)))}, {F0: orm.TimeOfDay{Hour: 1, Microsecond: 0}, F2: time.Date(2021, 3, 4, 5, 6, 7, 760892000, time.UTC), F3: -32768, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 431826000, time.UTC)))}}), randStep([]Rand46V2{{F0: orm.TimeOfDay{Hour: 15, Microsecond: 9}, F1: new(orm.Date(orm.NewDate(1927, 2, 14))), F2: time.Date(2030, 3, 4, 5, 6, 7, 220192000, time.UTC), F3: -32768, F7: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 651671000, time.UTC))), F8: new(uint32(0))}, {F0: orm.TimeOfDay{Hour: 2, Microsecond: 6}, F1: new(orm.Date(orm.NewDate(1992, 2, 20))), F2: time.Date(2026, 3, 4, 5, 6, 7, 936315000, time.UTC), F3: 32767, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F6: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 75052000, time.UTC))), F7: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 84307000, time.UTC))), F8: new(uint32(4294967295))}, {F0: orm.TimeOfDay{Hour: 9, Microsecond: 0}, F2: time.Date(1998, 3, 4, 5, 6, 7, 773614000, time.UTC), F3: -32768, F7: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 668960000, time.UTC)))}}), randStep([]Rand46V3{{F0: orm.TimeOfDay{Hour: 0, Microsecond: 9}, F1: new(orm.Date(orm.NewDate(2091, 2, 11))), F2: time.Date(1994, 3, 4, 5, 6, 7, 666428000, time.UTC), F3: 32767, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F6: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 835959000, time.UTC))), F7: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 625135000, time.UTC))), F8: new(uint32(4294967295)), F10: "\\", F11: new(uint32(4294967295))}, {F0: orm.TimeOfDay{Hour: 21, Microsecond: 4}, F1: new(orm.Date(orm.NewDate(2036, 2, 17))), F2: time.Date(2023, 3, 4, 5, 6, 7, 518952000, time.UTC), F3: -32768, F4: new(bool(true)), F8: new(uint32(0)), F10: ""}, {F0: orm.TimeOfDay{Hour: 20, Microsecond: 4}, F2: time.Date(1988, 3, 4, 5, 6, 7, 570586000, time.UTC), F3: 0, F4: new(bool(false)), F6: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 81837000, time.UTC))), F7: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 279421000, time.UTC))), F8: new(uint32(0)), F10: "a"}})},
	{randStep([]Rand47V0{{Ka: "k0", Kb: 1, F0: 5, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {Ka: "k0", Kb: 2, F0: -9223372036854775808, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {Ka: "k0", Kb: 3, F0: 0, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}}), randStep([]Rand47V1{{Ka: "k1", Kb: 1, F0: 0, F2: false}, {Ka: "k1", Kb: 2, F0: -9223372036854775808, F2: false}, {Ka: "k1", Kb: 3, F0: 9223372036854775807, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F2: false}}), randStep([]Rand47V2{{Ka: "k2", Kb: 1, F0: 9223372036854775807, F2: false, F3: 0}, {Ka: "k2", Kb: 2, F0: -9223372036854775808, F2: false, F3: 5}, {Ka: "k2", Kb: 3, F0: 9223372036854775807, F2: false, F3: 9223372036854775807}}), randStep([]Rand47V3{{Ka: "k3", Kb: 1, F0: 0, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F2: true, F3: 9223372036854775807, F4: 1}, {Ka: "k3", Kb: 2, F0: 5, F2: true, F3: 9223372036854775807, F4: 1}, {Ka: "k3", Kb: 3, F0: 9223372036854775807, F1: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F2: true, F3: 9223372036854775807, F4: 1}})},
	{randStep([]Rand48V0{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 17, Microsecond: 3}, F1: 7, F2: orm.NewDate(1975, 2, 11), F3: true, F4: time.Date(1983, 3, 4, 5, 6, 7, 835146000, time.UTC)}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 16, Microsecond: 1}, F1: -9, F2: orm.NewDate(2011, 2, 18), F3: true, F4: time.Date(2021, 3, 4, 5, 6, 7, 730100000, time.UTC)}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 20, Microsecond: 3}, F1: -2, F2: orm.NewDate(2016, 2, 22), F3: true, F4: time.Date(1972, 3, 4, 5, 6, 7, 443762000, time.UTC)}}), randStep([]Rand48V1{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 10, Microsecond: 9}, F1: -4, F2: orm.NewDate(2034, 2, 12), F3: false, F4: time.Date(2031, 3, 4, 5, 6, 7, 856712000, time.UTC), F5: new(int64(9223372036854775807))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 11, Microsecond: 7}, F1: 7, F2: orm.NewDate(2018, 2, 6), F3: true, F4: time.Date(2033, 3, 4, 5, 6, 7, 332360000, time.UTC), F5: new(int64(-9223372036854775808))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 19, Microsecond: 1}, F1: -5, F2: orm.NewDate(1918, 2, 24), F3: false, F4: time.Date(2012, 3, 4, 5, 6, 7, 172345000, time.UTC), F5: new(int64(-9223372036854775808))}}), randStep([]Rand48V2{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 16, Microsecond: 3}, F1: 7, F2: orm.NewDate(1901, 2, 23), F3: false, F4: time.Date(1992, 3, 4, 5, 6, 7, 683059000, time.UTC), F5: new(int64(-9223372036854775808)), F6: new(bool(true))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F1: 8, F2: orm.NewDate(1943, 2, 2), F3: true, F4: time.Date(1998, 3, 4, 5, 6, 7, 333843000, time.UTC), F5: new(int64(9223372036854775807))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 15, Microsecond: 5}, F1: 7, F2: orm.NewDate(1963, 2, 16), F3: true, F4: time.Date(2033, 3, 4, 5, 6, 7, 230530000, time.UTC), F6: new(bool(true))}}), randStep([]Rand48V3{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 19, Microsecond: 2}, F1: 4, F2: orm.NewDate(2039, 2, 19), F3: true, F4: time.Date(2007, 3, 4, 5, 6, 7, 338723000, time.UTC), F6: new(bool(true)), F7: 9223372036854775807}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 6, Microsecond: 8}, F1: -4, F2: orm.NewDate(2029, 2, 9), F3: true, F4: time.Date(2002, 3, 4, 5, 6, 7, 583772000, time.UTC), F5: new(int64(0)), F6: new(bool(true)), F7: 9223372036854775807}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 3, Microsecond: 6}, F1: 0, F2: orm.NewDate(2017, 2, 11), F3: false, F4: time.Date(1992, 3, 4, 5, 6, 7, 780127000, time.UTC), F5: new(int64(5)), F7: -9223372036854775808}})},
	{randStep([]Rand49V0{{ID: uuid.NewV7(), F0: "\\", F2: 0}, {ID: uuid.NewV7(), F0: "A", F1: new(int16(-32768)), F2: 0}, {ID: uuid.NewV7(), F0: "it's", F2: 0}}), randStep([]Rand49V1{{ID: uuid.NewV7(), F0: "\\", F1: new(int16(-32768)), F2: 0, F4: new(orm.Date(orm.NewDate(2012, 2, 10)))}, {ID: uuid.NewV7(), F0: "a", F1: new(int16(0)), F2: 0, F3: new(time.Time(time.Date(2017, 3, 4, 5, 6, 7, 349466000, time.UTC)))}, {ID: uuid.NewV7(), F0: "a ", F1: new(int16(32767)), F2: 0, F4: new(orm.Date(orm.NewDate(1956, 2, 5)))}}), randStep([]Rand49V2{{ID: uuid.NewV7(), F0: "it's", F1: new(int16(0)), F2: 0, F5: "b", F6: 4294967295, F8: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 943448000, time.UTC)))}, {ID: uuid.NewV7(), F0: "a ", F2: 0, F3: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 112642000, time.UTC))), F5: "a", F6: 4294967295}, {ID: uuid.NewV7(), F0: "a", F1: new(int16(0)), F2: 0, F3: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 142927000, time.UTC))), F5: "a", F6: 4294967295, F8: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 844708000, time.UTC)))}}), randStep([]Rand49V3{{ID: uuid.NewV7(), F0: "a", F2: 0, F3: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 357928000, time.UTC))), F5: "b", F6: 4294967295, F10: new(time.Time(time.Date(1999, 3, 4, 5, 6, 7, 946099000, time.UTC)))}, {ID: uuid.NewV7(), F0: "a", F2: 0, F3: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 322099000, time.UTC))), F4: new(orm.Date(orm.NewDate(1924, 2, 25))), F5: "b", F6: 4294967295, F7: new(string("A")), F9: new(orm.Date(orm.NewDate(1977, 2, 4)))}, {ID: uuid.NewV7(), F0: "5", F2: 4294967295, F3: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 413030000, time.UTC))), F4: new(orm.Date(orm.NewDate(1980, 2, 13))), F5: "b", F6: 0, F7: new(string("a")), F8: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 713608000, time.UTC))), F10: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 650342000, time.UTC)))}})},
	{randStep([]Rand50V0{{F1: new(int16(-32768))}, {F0: new(int64(5)), F2: new(uint32(4294967295))}, {F0: new(int64(5)), F1: new(int16(0)), F2: new(uint32(4294967295))}}), randStep([]Rand50V1{{F0: new(int64(5)), F1: new(int16(-32768)), F2: new(uint32(4294967295)), F4: 5, F5: new(orm.Date(orm.NewDate(1955, 2, 27))), F6: 0}, {F0: new(int64(-9223372036854775808)), F1: new(int16(0)), F2: new(uint32(0)), F3: new(int16(0)), F4: -5, F5: new(orm.Date(orm.NewDate(2017, 2, 5))), F6: 1.5}, {F0: new(int64(0)), F2: new(uint32(0)), F4: -7, F5: new(orm.Date(orm.NewDate(2097, 2, 27))), F6: -2.25}}), randStep([]Rand50V2{{F0: new(int64(5)), F1: new(int16(-32768)), F2: new(uint32(4294967295)), F3: new(int16(-32768)), F4: -6, F5: new(orm.Date(orm.NewDate(1998, 2, 24))), F6: 1.5}, {F1: new(int16(0)), F2: new(uint32(0)), F4: 7, F5: new(orm.Date(orm.NewDate(2040, 2, 6))), F6: 0, F7: new(orm.Date(orm.NewDate(1959, 2, 5)))}, {F1: new(int16(-32768)), F3: new(int16(0)), F4: -5, F5: new(orm.Date(orm.NewDate(1905, 2, 17))), F6: 1.5}}), randStep([]Rand50V3{{F1: new(int16(32767)), F2: new(uint32(0)), F4: -2, F5: new(orm.Date(orm.NewDate(2095, 2, 22))), F6: -2.25, F7: new(orm.Date(orm.NewDate(1956, 2, 11))), F8: new(int16(-32768))}, {F1: new(int16(-32768)), F2: new(uint32(0)), F3: new(int16(-32768)), F4: 9, F6: 1.5, F8: new(int16(-32768))}, {F1: new(int16(0)), F4: -9, F6: 1e+300, F7: new(orm.Date(orm.NewDate(1932, 2, 17))), F8: new(int16(0))}})},
	{randStep([]Rand51V0{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 16, Microsecond: 1}, F2: time.Date(2011, 3, 4, 5, 6, 7, 576529000, time.UTC)}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 5, Microsecond: 8}, F1: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 235433000, time.UTC))), F2: time.Date(2003, 3, 4, 5, 6, 7, 292243000, time.UTC)}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 17, Microsecond: 2}, F2: time.Date(1997, 3, 4, 5, 6, 7, 321166000, time.UTC)}}), randStep([]Rand51V1{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 10, Microsecond: 3}, F1: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 117636000, time.UTC))), F2: time.Date(2034, 3, 4, 5, 6, 7, 804493000, time.UTC), F3: false}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 21, Microsecond: 8}, F1: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 486098000, time.UTC))), F2: time.Date(2029, 3, 4, 5, 6, 7, 192273000, time.UTC), F3: true, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 4}))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 11, Microsecond: 9}, F1: new(time.Time(time.Date(2007, 3, 4, 5, 6, 7, 189570000, time.UTC))), F2: time.Date(2013, 3, 4, 5, 6, 7, 778991000, time.UTC), F3: true}}), randStep([]Rand51V2{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 22, Microsecond: 7}, F1: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 666285000, time.UTC))), F2: time.Date(2008, 3, 4, 5, 6, 7, 202111000, time.UTC), F3: true, F5: new(int32(2)), F6: new(orm.Date(orm.NewDate(2000, 2, 9))), F7: new(orm.Date(orm.NewDate(2099, 2, 18)))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 6, Microsecond: 5}, F2: time.Date(2013, 3, 4, 5, 6, 7, 786574000, time.UTC), F3: true, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 7})), F6: new(orm.Date(orm.NewDate(2098, 2, 7)))}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 23, Microsecond: 1}, F1: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 983522000, time.UTC))), F2: time.Date(1977, 3, 4, 5, 6, 7, 549498000, time.UTC), F3: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 4})), F5: new(int32(2)), F7: new(orm.Date(orm.NewDate(1984, 2, 20)))}}), randStep([]Rand51V3{{ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 0, Microsecond: 6}, F1: new(time.Time(time.Date(1974, 3, 4, 5, 6, 7, 337412000, time.UTC))), F2: time.Date(2021, 3, 4, 5, 6, 7, 123668000, time.UTC), F3: true, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 2})), F6: new(orm.Date(orm.NewDate(1906, 2, 19))), F7: new(orm.Date(orm.NewDate(2091, 2, 7))), F8: 9223372036854775807, F9: 2}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 14, Microsecond: 8}, F1: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 757731000, time.UTC))), F2: time.Date(1999, 3, 4, 5, 6, 7, 667608000, time.UTC), F3: true, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 6})), F6: new(orm.Date(orm.NewDate(1979, 2, 28))), F7: new(orm.Date(orm.NewDate(1973, 2, 2))), F8: 9223372036854775807, F9: 2}, {ID: uuid.NewV7(), F0: orm.TimeOfDay{Hour: 4, Microsecond: 2}, F2: time.Date(2006, 3, 4, 5, 6, 7, 946507000, time.UTC), F3: true, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 5})), F5: new(int32(2)), F6: new(orm.Date(orm.NewDate(2016, 2, 3))), F7: new(orm.Date(orm.NewDate(1908, 2, 19))), F8: 9223372036854775807, F9: -3}})},
	{randStep([]Rand52V0{{F0: true, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F2: orm.TimeOfDay{Hour: 18, Microsecond: 0}, F3: -6, F4: []byte{0, 255, 72}}, {F0: true, F2: orm.TimeOfDay{Hour: 4, Microsecond: 2}, F3: -8, F4: []byte{0, 255, 83}}, {F0: false, F2: orm.TimeOfDay{Hour: 9, Microsecond: 0}, F3: 3, F4: []byte{0, 255, 177}}}), randStep([]Rand52V1{{F0: true, F2: orm.TimeOfDay{Hour: 23, Microsecond: 2}, F3: -5, F4: []byte{0, 255, 77}, F5: 32767, F6: new(string("\\")), F7: new(int64(0))}, {F0: true, F2: orm.TimeOfDay{Hour: 1, Microsecond: 6}, F3: 0, F4: []byte{0, 255, 108}, F5: 0, F7: new(int64(-9223372036854775808))}, {F0: true, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 7})), F2: orm.TimeOfDay{Hour: 3, Microsecond: 5}, F3: -6, F4: []byte{0, 255, 157}, F5: -32768, F6: new(string("a ")), F7: new(int64(-9223372036854775808))}}), randStep([]Rand52V2{{F0: false, F2: orm.TimeOfDay{Hour: 21, Microsecond: 5}, F3: -3, F4: []byte{0, 255, 112}, F5: 32767, F8: true, F9: -9223372036854775808}, {F0: false, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 2})), F2: orm.TimeOfDay{Hour: 1, Microsecond: 7}, F3: -5, F4: []byte{0, 255, 108}, F5: -32768, F6: new(string("")), F7: new(int64(-9223372036854775808)), F8: true, F9: -9223372036854775808}, {F0: true, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 3})), F2: orm.TimeOfDay{Hour: 12, Microsecond: 6}, F3: 4, F4: []byte{0, 255, 13}, F5: 0, F6: new(string("a ")), F7: new(int64(-9223372036854775808)), F8: true, F9: 9223372036854775807}}), randStep([]Rand52V3{{F0: false, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 3})), F2: orm.TimeOfDay{Hour: 8, Microsecond: 8}, F3: 0, F4: []byte{0, 255, 101}, F5: 0, F6: new(string("a")), F7: new(int64(-9223372036854775808)), F8: false, F9: 9223372036854775807, F10: new(orm.Date(orm.NewDate(2092, 2, 25))), F11: new(bool(false)), F12: 0, F13: "A"}, {F0: false, F2: orm.TimeOfDay{Hour: 0, Microsecond: 1}, F3: -6, F4: []byte{0, 255, 220}, F5: 32767, F8: true, F9: -9223372036854775808, F10: new(orm.Date(orm.NewDate(1934, 2, 27))), F11: new(bool(false)), F12: 0, F13: "it's"}, {F0: true, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 0})), F2: orm.TimeOfDay{Hour: 7, Microsecond: 5}, F3: 8, F4: []byte{0, 255, 177}, F5: -32768, F6: new(string("A")), F8: false, F9: 0, F10: new(orm.Date(orm.NewDate(1939, 2, 8))), F11: new(bool(false)), F12: 0, F13: "\\"}})},
	{randStep([]Rand53V0{{ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(1984, 2, 27)))}, {ID: uuid.NewV7(), F0: 5, F2: new(int64(5))}, {ID: uuid.NewV7(), F0: 5, F1: new(orm.Date(orm.NewDate(2006, 2, 3))), F2: new(int64(-9223372036854775808))}}), randStep([]Rand53V1{{ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(1906, 2, 8))), F2: new(int64(0)), F3: -9223372036854775808, F5: new(uuid.UUID(uuid.NewV7())), F6: false}, {ID: uuid.NewV7(), F0: 9223372036854775807, F1: new(orm.Date(orm.NewDate(1972, 2, 17))), F2: new(int64(-9223372036854775808)), F3: -9223372036854775808, F5: new(uuid.UUID(uuid.NewV7())), F6: true}, {ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(1989, 2, 8))), F3: 0, F6: false}}), randStep([]Rand53V2{{ID: uuid.NewV7(), F0: 9223372036854775807, F1: new(orm.Date(orm.NewDate(1992, 2, 24))), F2: new(int64(9223372036854775807)), F3: -9223372036854775808, F4: new(uuid.UUID(uuid.NewV7())), F6: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F9: 9223372036854775807}, {ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(2048, 2, 7))), F2: new(int64(9223372036854775807)), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F6: false, F9: 0}, {ID: uuid.NewV7(), F0: -9223372036854775808, F2: new(int64(-9223372036854775808)), F3: 9223372036854775807, F5: new(uuid.UUID(uuid.NewV7())), F6: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F9: 9223372036854775807}}), randStep([]Rand53V3{{ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(2006, 2, 12))), F2: new(int64(-9223372036854775808)), F3: -9223372036854775808, F6: true, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F9: 9223372036854775807, F10: -3}, {ID: uuid.NewV7(), F0: -9223372036854775808, F1: new(orm.Date(orm.NewDate(1907, 2, 4))), F2: new(int64(5)), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F6: false, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F9: 9223372036854775807, F10: 2}, {ID: uuid.NewV7(), F0: 0, F1: new(orm.Date(orm.NewDate(1918, 2, 12))), F3: 0, F6: false, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F9: 0, F10: 1}})},
	{randStep([]Rand54V0{{Ka: "k0", Kb: 1, F0: []byte{0, 255, 77}}, {Ka: "k0", Kb: 2, F0: []byte{0, 255, 71}}, {Ka: "k0", Kb: 3, F0: []byte{0, 255, 57}}}), randStep([]Rand54V1{{Ka: "k1", Kb: 1, F0: []byte{0, 255, 14}, F2: false, F3: "a", F4: 0, F5: 0}, {Ka: "k1", Kb: 2, F0: []byte{0, 255, 206}, F2: true, F3: "it's", F4: 0, F5: 0}, {Ka: "k1", Kb: 3, F0: []byte{0, 255, 158}, F2: true, F3: "a ", F4: -2.25, F5: -32768}}), randStep([]Rand54V2{{Ka: "k2", Kb: 1, F0: []byte{0, 255, 238}, F2: false, F3: "a", F4: 0, F5: 32767, F6: -9223372036854775808, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F8: 0}, {Ka: "k2", Kb: 2, F0: []byte{0, 255, 68}, F2: true, F3: "A", F4: 1e+300, F5: 0, F6: 5, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 2})), F8: 0}, {Ka: "k2", Kb: 3, F0: []byte{0, 255, 57}, F2: false, F3: "A", F4: -2.25, F5: 0, F6: 0, F8: 0}}), randStep([]Rand54V3{{Ka: "k3", Kb: 1, F0: []byte{0, 255, 103}, F2: true, F3: "it's", F4: 0, F5: 32767, F6: 5, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 7})), F8: 0, F9: 2}, {Ka: "k3", Kb: 2, F0: []byte{0, 255, 172}, F2: false, F3: "a", F4: 1e+300, F5: -32768, F6: 0, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 5})), F8: 4294967295, F9: 1}, {Ka: "k3", Kb: 3, F0: []byte{0, 255, 219}, F2: false, F3: "A", F4: -2.25, F5: 32767, F6: 0, F8: 4294967295, F9: 1}})},
	{randStep([]Rand55V0{{ID: uuid.NewV7(), F0: "\\", F1: 0}, {ID: uuid.NewV7(), F0: "it's", F1: 5}, {ID: uuid.NewV7(), F0: "", F1: 5}}), randStep([]Rand55V1{{ID: uuid.NewV7(), F0: "A", F1: 0, F2: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 728526000, time.UTC))), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 8})), F4: "ข ค"}, {ID: uuid.NewV7(), F0: "a", F1: 5, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 1})), F4: "ข ค"}, {ID: uuid.NewV7(), F0: "it's", F1: 9223372036854775807, F4: "ข ค"}}), randStep([]Rand55V2{{ID: uuid.NewV7(), F0: "A", F1: 9223372036854775807, F4: "ข ค", F6: "93", F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 0}))}, {ID: uuid.NewV7(), F0: "ก ไก่", F1: -9223372036854775808, F2: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 977080000, time.UTC))), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 9})), F4: "ก", F5: new(uint32(4294967295)), F6: "45", F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 9}))}, {ID: uuid.NewV7(), F0: "a", F1: 9223372036854775807, F4: "ก", F5: new(uint32(0)), F6: "ก ไก่"}}), randStep([]Rand55V3{{ID: uuid.NewV7(), F0: "\\", F1: 0, F2: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 959456000, time.UTC))), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 5})), F4: "ก", F5: new(uint32(0)), F6: "", F8: 0, F9: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 701714000, time.UTC)))}, {ID: uuid.NewV7(), F0: "", F1: -9223372036854775808, F2: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 364186000, time.UTC))), F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 8})), F4: "ก", F5: new(uint32(4294967295)), F6: "69", F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 6})), F8: 4294967295}, {ID: uuid.NewV7(), F0: "it's", F1: 5, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 4})), F4: "ก", F6: "a", F8: 4294967295, F9: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 664241000, time.UTC)))}})},
	{randStep([]Rand56V0{{Ka: "k0", Kb: 1, F0: orm.TimeOfDay{Hour: 11, Microsecond: 4}, F1: -32768, F2: "A", F3: uuid.NewV7(), F4: 4294967295}, {Ka: "k0", Kb: 2, F0: orm.TimeOfDay{Hour: 17, Microsecond: 1}, F1: 32767, F2: "A", F3: uuid.NewV7(), F4: 0}, {Ka: "k0", Kb: 3, F0: orm.TimeOfDay{Hour: 7, Microsecond: 0}, F1: -32768, F2: "a ", F3: uuid.NewV7(), F4: 4294967295}}), randStep([]Rand56V1{{Ka: "k1", Kb: 1, F0: orm.TimeOfDay{Hour: 7, Microsecond: 1}, F1: 0, F2: "\\", F3: uuid.NewV7(), F4: 4294967295}, {Ka: "k1", Kb: 2, F0: orm.TimeOfDay{Hour: 13, Microsecond: 2}, F1: -32768, F2: "it's", F3: uuid.NewV7(), F4: 4294967295}, {Ka: "k1", Kb: 3, F0: orm.TimeOfDay{Hour: 12, Microsecond: 5}, F1: 0, F2: "A", F3: uuid.NewV7(), F4: 0, F5: new(orm.Date(orm.NewDate(2027, 2, 14)))}}), randStep([]Rand56V2{{Ka: "k2", Kb: 1, F0: orm.TimeOfDay{Hour: 5, Microsecond: 6}, F1: -32768, F2: "a", F3: uuid.NewV7(), F4: 4294967295, F5: new(orm.Date(orm.NewDate(1936, 2, 2))), F6: 32767, F7: new(int64(-9223372036854775808)), F8: new(int16(2))}, {Ka: "k2", Kb: 2, F0: orm.TimeOfDay{Hour: 0, Microsecond: 2}, F1: 0, F2: "63", F3: uuid.NewV7(), F4: 0, F6: 0, F7: new(int64(9223372036854775807)), F8: new(int16(1))}, {Ka: "k2", Kb: 3, F0: orm.TimeOfDay{Hour: 21, Microsecond: 8}, F1: -32768, F2: "", F3: uuid.NewV7(), F4: 4294967295, F6: 0, F8: new(int16(2))}}), randStep([]Rand56V3{{Ka: "k3", Kb: 1, F0: orm.TimeOfDay{Hour: 22, Microsecond: 5}, F1: 0, F2: "70", F3: uuid.NewV7(), F4: 0, F6: -32768, F7: new(int64(9223372036854775807)), F9: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 467218000, time.UTC))), F10: new(int16(0))}, {Ka: "k3", Kb: 2, F0: orm.TimeOfDay{Hour: 9, Microsecond: 1}, F1: -32768, F2: "\\", F3: uuid.NewV7(), F4: 0, F5: new(orm.Date(orm.NewDate(2062, 2, 24))), F6: 0, F7: new(int64(0)), F8: new(int16(2)), F9: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 542847000, time.UTC))), F10: new(int16(32767))}, {Ka: "k3", Kb: 3, F0: orm.TimeOfDay{Hour: 15, Microsecond: 7}, F1: 32767, F2: "a ", F3: uuid.NewV7(), F4: 4294967295, F5: new(orm.Date(orm.NewDate(1911, 2, 21))), F6: 0, F8: new(int16(1)), F10: new(int16(0))}})},
	{randStep([]Rand57V0{{F0: new(float64(1.5)), F1: uuid.NewV7()}, {F0: new(float64(1.5)), F1: uuid.NewV7()}, {F0: new(float64(1e+300)), F1: uuid.NewV7()}}), randStep([]Rand57V1{{F0: new(float64(1e+300)), F1: uuid.NewV7(), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 3}))}, {F1: uuid.NewV7()}, {F1: uuid.NewV7(), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 1}))}}), randStep([]Rand57V2{{F1: uuid.NewV7(), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 7})), F3: new(int32(-6)), F5: 2, F6: 0}, {F0: new(float64(-2.25)), F1: uuid.NewV7(), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 4})), F3: new(int32(-3)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 6})), F5: 3, F6: 0}, {F0: new(float64(-2.25)), F1: uuid.NewV7(), F5: 2, F6: 0}}), randStep([]Rand57V3{{F0: new(float64(1.5)), F1: uuid.NewV7(), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 8})), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 3})), F5: 8, F6: -2.25, F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5})))}, {F1: uuid.NewV7(), F3: new(int32(-6)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 8})), F5: -1, F6: 1.5, F8: new(uuid.UUID(uuid.NewV7()))}, {F0: new(float64(1.5)), F1: uuid.NewV7(), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 2})), F3: new(int32(5)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 8})), F5: 0, F6: 1.5, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}})},
	{randStep([]Rand58V0{{ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewDate(1908, 2, 28), F3: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 20437000, time.UTC)))}, {ID: uuid.NewV7(), F0: -2.25, F1: orm.NewDate(2003, 2, 17), F2: new(orm.Date(orm.NewDate(2093, 2, 6))), F3: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 793547000, time.UTC)))}, {ID: uuid.NewV7(), F0: -2.25, F1: orm.NewDate(2043, 2, 28)}}), randStep([]Rand58V1{{ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1918, 2, 3), F2: new(orm.Date(orm.NewDate(2092, 2, 8))), F4: -9223372036854775808, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewDate(2011, 2, 9), F4: 5, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F7: new(bool(true))}, {ID: uuid.NewV7(), F0: 1.5, F1: orm.NewDate(2089, 2, 8), F2: new(orm.Date(orm.NewDate(1953, 2, 10))), F3: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 408072000, time.UTC))), F4: 9223372036854775807, F5: new(orm.Date(orm.NewDate(1967, 2, 21))), F7: new(bool(false))}}), randStep([]Rand58V2{{ID: uuid.NewV7(), F0: -2.25, F1: orm.NewDate(1993, 2, 18), F2: new(orm.Date(orm.NewDate(2036, 2, 4))), F4: 9223372036854775807, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F7: new(bool(false)), F8: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1978, 2, 24), F3: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 551738000, time.UTC))), F4: -9223372036854775808, F5: new(orm.Date(orm.NewDate(1993, 2, 5))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F7: new(bool(false)), F8: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewDate(2063, 2, 4), F4: 5, F5: new(orm.Date(orm.NewDate(2071, 2, 7))), F7: new(bool(true))}}), randStep([]Rand58V3{{ID: uuid.NewV7(), F0: 1.5, F1: orm.NewDate(2075, 2, 25), F2: new(orm.Date(orm.NewDate(2046, 2, 27))), F4: 5, F5: new(orm.Date(orm.NewDate(2036, 2, 27))), F7: new(bool(true)), F8: new(uuid.UUID(uuid.NewV7())), F9: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 860575000, time.UTC)))}, {ID: uuid.NewV7(), F0: 1e+300, F1: orm.NewDate(2014, 2, 17), F2: new(orm.Date(orm.NewDate(2077, 2, 26))), F4: 5, F5: new(orm.Date(orm.NewDate(1948, 2, 11))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: 1.5, F1: orm.NewDate(2092, 2, 8), F2: new(orm.Date(orm.NewDate(2049, 2, 20))), F4: 0, F5: new(orm.Date(orm.NewDate(1951, 2, 7))), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F9: new(time.Time(time.Date(2026, 3, 4, 5, 6, 7, 743280000, time.UTC)))}})},
	{randStep([]Rand59V0{{Ka: "k0", Kb: 1, F0: uuid.NewV7(), F1: new(int64(9223372036854775807))}, {Ka: "k0", Kb: 2, F0: uuid.NewV7(), F1: new(int64(5))}, {Ka: "k0", Kb: 3, F0: uuid.NewV7(), F1: new(int64(0))}}), randStep([]Rand59V1{{Ka: "k1", Kb: 1, F0: uuid.NewV7(), F1: new(int64(-9223372036854775808)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F5: -9223372036854775808}, {Ka: "k1", Kb: 2, F0: uuid.NewV7(), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F5: 0}, {Ka: "k1", Kb: 3, F0: uuid.NewV7(), F1: new(int64(9223372036854775807)), F3: new(int64(5)), F4: new(uuid.UUID(uuid.NewV7())), F5: -9223372036854775808}}), randStep([]Rand59V2{{Ka: "k2", Kb: 1, F0: uuid.NewV7(), F1: new(int64(-9223372036854775808)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F5: -9223372036854775808, F6: 1.5}, {Ka: "k2", Kb: 2, F0: uuid.NewV7(), F1: new(int64(9223372036854775807)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F3: new(int64(0)), F5: 9223372036854775807, F6: 0}, {Ka: "k2", Kb: 3, F0: uuid.NewV7(), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F5: -9223372036854775808, F6: -2.25, F7: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 586855000, time.UTC)))}}), randStep([]Rand59V3{{Ka: "k3", Kb: 1, F0: uuid.NewV7(), F1: new(int64(-9223372036854775808)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F3: new(int64(5)), F4: new(uuid.UUID(uuid.NewV7())), F5: 9223372036854775807, F6: 1.5, F7: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 640474000, time.UTC))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}, {Ka: "k3", Kb: 2, F0: uuid.NewV7(), F1: new(int64(5)), F5: 9223372036854775807, F6: 1.5, F7: new(time.Time(time.Date(1983, 3, 4, 5, 6, 7, 392539000, time.UTC)))}, {Ka: "k3", Kb: 3, F0: uuid.NewV7(), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F5: 9223372036854775807, F6: 1e+300, F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F9: new(int16(32767))}})},
	{randStep([]Rand60V0{{F0: 5, F1: "78", F2: new(orm.Date(orm.NewDate(2038, 2, 25))), F3: new(string("ก ไก่")), F4: -6}, {F0: 0, F1: "\\", F2: new(orm.Date(orm.NewDate(2013, 2, 25))), F3: new(string("\\")), F4: 1}, {F0: 5, F1: "ก ไก่", F3: new(string("")), F4: 3}}), randStep([]Rand60V1{{F0: 9223372036854775807, F1: "a ", F4: -7, F5: new(bool(false))}, {F0: 5, F1: "a ", F4: 4, F5: new(bool(false))}, {F0: 5, F1: "a", F2: new(orm.Date(orm.NewDate(1992, 2, 1))), F3: new(string("\\")), F4: 0, F5: new(bool(true))}}), randStep([]Rand60V2{{F0: 5, F1: "\\", F3: new(string("")), F4: -4, F5: new(bool(false)), F6: false, F7: -2.25}, {F0: 0, F1: "it's", F3: new(string("")), F4: 9, F5: new(bool(false)), F6: true, F7: 1e+300, F8: new(uint32(0))}, {F0: 5, F1: "", F4: 5, F5: new(bool(false)), F6: true, F7: 1.5}}), randStep([]Rand60V3{{F0: -9223372036854775808, F1: "it's", F3: new(string("A")), F4: -5, F5: new(bool(false)), F6: false, F7: 0, F10: 0, F11: 1.5}, {F0: -9223372036854775808, F1: "a ", F2: new(orm.Date(orm.NewDate(1950, 2, 8))), F3: new(string("\\")), F4: 5, F5: new(bool(false)), F6: true, F7: 1.5, F8: new(uint32(4294967295)), F10: 0, F11: -2.25}, {F0: -9223372036854775808, F1: "a", F2: new(orm.Date(orm.NewDate(1933, 2, 19))), F3: new(string("a ")), F4: -1, F5: new(bool(false)), F6: true, F7: -2.25, F10: -32768, F11: -2.25}})},
	{randStep([]Rand61V0{{Ka: "k0", Kb: 1, F0: orm.TimeOfDay{Hour: 15, Microsecond: 6}, F2: time.Date(2013, 3, 4, 5, 6, 7, 805731000, time.UTC), F3: orm.TimeOfDay{Hour: 19, Microsecond: 5}}, {Ka: "k0", Kb: 2, F0: orm.TimeOfDay{Hour: 15, Microsecond: 2}, F1: new(uint32(0)), F2: time.Date(1979, 3, 4, 5, 6, 7, 282991000, time.UTC), F3: orm.TimeOfDay{Hour: 22, Microsecond: 6}}, {Ka: "k0", Kb: 3, F0: orm.TimeOfDay{Hour: 21, Microsecond: 8}, F1: new(uint32(4294967295)), F2: time.Date(1973, 3, 4, 5, 6, 7, 812736000, time.UTC), F3: orm.TimeOfDay{Hour: 20, Microsecond: 2}}}), randStep([]Rand61V1{{Ka: "k1", Kb: 1, F0: orm.TimeOfDay{Hour: 10, Microsecond: 6}, F2: time.Date(1984, 3, 4, 5, 6, 7, 74597000, time.UTC), F3: orm.TimeOfDay{Hour: 19, Microsecond: 1}}, {Ka: "k1", Kb: 2, F0: orm.TimeOfDay{Hour: 4, Microsecond: 7}, F1: new(uint32(0)), F2: time.Date(2014, 3, 4, 5, 6, 7, 159565000, time.UTC), F3: orm.TimeOfDay{Hour: 10, Microsecond: 0}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F6: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 129678000, time.UTC)))}, {Ka: "k1", Kb: 3, F0: orm.TimeOfDay{Hour: 5, Microsecond: 8}, F2: time.Date(2032, 3, 4, 5, 6, 7, 493594000, time.UTC), F3: orm.TimeOfDay{Hour: 20, Microsecond: 5}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F6: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 115389000, time.UTC))), F7: new(orm.Date(orm.NewDate(1928, 2, 4)))}}), randStep([]Rand61V2{{Ka: "k2", Kb: 1, F0: orm.TimeOfDay{Hour: 17, Microsecond: 2}, F2: time.Date(2021, 3, 4, 5, 6, 7, 736272000, time.UTC), F3: orm.TimeOfDay{Hour: 17, Microsecond: 5}, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 9})), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F7: new(orm.Date(orm.NewDate(1943, 2, 20))), F8: 1e+300, F9: 4}, {Ka: "k2", Kb: 2, F0: orm.TimeOfDay{Hour: 6, Microsecond: 4}, F2: time.Date(2001, 3, 4, 5, 6, 7, 22960000, time.UTC), F3: orm.TimeOfDay{Hour: 1, Microsecond: 4}, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 8})), F8: 1.5, F9: 4}, {Ka: "k2", Kb: 3, F0: orm.TimeOfDay{Hour: 5, Microsecond: 6}, F1: new(uint32(4294967295)), F2: time.Date(2031, 3, 4, 5, 6, 7, 740775000, time.UTC), F3: orm.TimeOfDay{Hour: 13, Microsecond: 0}, F7: new(orm.Date(orm.NewDate(2093, 2, 28))), F8: 0, F9: -5}}), randStep([]Rand61V3{{Ka: "k3", Kb: 1, F0: orm.TimeOfDay{Hour: 23, Microsecond: 3}, F1: new(uint32(0)), F2: time.Date(1975, 3, 4, 5, 6, 7, 972847000, time.UTC), F3: orm.TimeOfDay{Hour: 8, Microsecond: 9}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F6: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 554892000, time.UTC))), F7: new(orm.Date(orm.NewDate(1982, 2, 7))), F8: 0, F9: -3}, {Ka: "k3", Kb: 2, F0: orm.TimeOfDay{Hour: 21, Microsecond: 5}, F2: time.Date(1999, 3, 4, 5, 6, 7, 117190000, time.UTC), F3: orm.TimeOfDay{Hour: 10, Microsecond: 4}, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 7})), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F6: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 747655000, time.UTC))), F8: 0, F9: 7}, {Ka: "k3", Kb: 3, F0: orm.TimeOfDay{Hour: 8, Microsecond: 7}, F1: new(uint32(4294967295)), F2: time.Date(1976, 3, 4, 5, 6, 7, 639954000, time.UTC), F3: orm.TimeOfDay{Hour: 13, Microsecond: 9}, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 2})), F7: new(orm.Date(orm.NewDate(2004, 2, 24))), F8: 0, F9: 2}})},
	{randStep([]Rand62V0{{ID: uuid.NewV7(), F0: 1e+300, F1: 1.5}, {ID: uuid.NewV7(), F0: -2.25, F1: -2.25}, {ID: uuid.NewV7(), F0: 1.5, F1: -2.25}}), randStep([]Rand62V1{{ID: uuid.NewV7(), F0: 0, F1: 1e+300, F2: true, F3: new(orm.Date(orm.NewDate(1970, 2, 27))), F4: ""}, {ID: uuid.NewV7(), F0: 0, F1: 0, F2: true, F3: new(orm.Date(orm.NewDate(1960, 2, 5))), F4: "a "}, {ID: uuid.NewV7(), F0: -2.25, F1: -2.25, F2: false, F4: ""}}), randStep([]Rand62V2{{ID: uuid.NewV7(), F0: 0, F1: 1.5, F2: true, F3: new(orm.Date(orm.NewDate(2074, 2, 10))), F4: "A", F5: 7, F6: true, F7: new(uuid.UUID(uuid.NewV7())), F8: 0}, {ID: uuid.NewV7(), F0: 1.5, F1: -2.25, F2: false, F3: new(orm.Date(orm.NewDate(1967, 2, 13))), F4: "ก ไก่", F5: -9, F6: true, F8: 0}, {ID: uuid.NewV7(), F0: 0, F1: 1.5, F2: true, F3: new(orm.Date(orm.NewDate(1980, 2, 15))), F4: "12", F5: 0, F6: true, F8: 0}}), randStep([]Rand62V3{{ID: uuid.NewV7(), F0: -2.25, F1: 1e+300, F2: true, F3: new(orm.Date(orm.NewDate(1941, 2, 14))), F4: "43", F5: -9, F6: true, F8: -32768, F9: new(uint32(4294967295))}, {ID: uuid.NewV7(), F0: 1.5, F1: 0, F2: false, F3: new(orm.Date(orm.NewDate(2093, 2, 15))), F4: "a", F5: -7, F6: true, F8: 32767}, {ID: uuid.NewV7(), F0: -2.25, F1: -2.25, F2: true, F3: new(orm.Date(orm.NewDate(2044, 2, 21))), F4: "it's", F5: 4, F6: true, F7: new(uuid.UUID(uuid.NewV7())), F8: 0}})},
	{randStep([]Rand63V0{{F0: 32767, F1: 0, F2: true}, {F0: 0, F1: 0, F2: false}, {F0: -32768, F1: 32767, F2: false}}), randStep([]Rand63V1{{F0: 32767, F1: 32767, F2: true, F5: 4294967295}, {F0: -32768, F1: 32767, F2: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 8})), F5: 4294967295}, {F0: 32767, F1: -32768, F2: false, F3: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 808298000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 3})), F5: 0}}), randStep([]Rand63V2{{F0: 0, F1: -32768, F2: false, F5: 4294967295, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F8: 0, F9: -3}, {F0: -32768, F1: -32768, F2: true, F5: 4294967295, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F8: 0, F9: 2}, {F0: -32768, F1: 0, F2: false, F3: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 41834000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 7})), F5: 0, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: -32768, F9: 1}}), randStep([]Rand63V3{{F0: 32767, F1: -32768, F2: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 9})), F5: 0, F8: -32768, F9: 1, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}, {F0: -32768, F1: 32767, F2: true, F3: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 898971000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 6})), F5: 4294967295, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: 0, F9: 1}, {F0: 0, F1: 32767, F2: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 5})), F5: 4294967295, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: 0, F9: -3, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}})},
	{randStep([]Rand64V0{{Ka: "k0", Kb: 1, F0: uuid.NewV7(), F1: "", F2: 9223372036854775807, F3: new(float64(1.5))}, {Ka: "k0", Kb: 2, F0: uuid.NewV7(), F1: "a ", F2: 9223372036854775807, F3: new(float64(1.5))}, {Ka: "k0", Kb: 3, F0: uuid.NewV7(), F1: "", F2: 5, F3: new(float64(0))}}), randStep([]Rand64V1{{Ka: "k1", Kb: 1, F0: uuid.NewV7(), F1: "\\", F2: 0, F3: new(float64(1e+300)), F4: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 693720000, time.UTC))), F5: "ก", F6: new(orm.Date(orm.NewDate(1925, 2, 22)))}, {Ka: "k1", Kb: 2, F0: uuid.NewV7(), F1: "A", F2: -9223372036854775808, F3: new(float64(-2.25)), F4: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 94458000, time.UTC))), F5: "ก", F6: new(orm.Date(orm.NewDate(2063, 2, 1)))}, {Ka: "k1", Kb: 3, F0: uuid.NewV7(), F1: "\\", F2: 0, F4: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 102193000, time.UTC))), F5: "ก"}}), randStep([]Rand64V2{{Ka: "k2", Kb: 1, F0: uuid.NewV7(), F1: "ก ไก่", F2: 9223372036854775807, F3: new(float64(1e+300)), F4: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 7470000, time.UTC))), F5: "ก", F6: new(orm.Date(orm.NewDate(1979, 2, 4)))}, {Ka: "k2", Kb: 2, F0: uuid.NewV7(), F1: "it's", F2: 9223372036854775807, F3: new(float64(1.5)), F5: "ข ค", F6: new(orm.Date(orm.NewDate(1904, 2, 14))), F7: new(string("A")), F8: new(orm.Date(orm.NewDate(1960, 2, 27)))}, {Ka: "k2", Kb: 3, F0: uuid.NewV7(), F1: "86", F2: 0, F5: "ข ค", F8: new(orm.Date(orm.NewDate(1939, 2, 6)))}}), randStep([]Rand64V3{{Ka: "k3", Kb: 1, F0: uuid.NewV7(), F1: "it's", F2: -9223372036854775808, F3: new(float64(1.5)), F4: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 995137000, time.UTC))), F5: "ก", F6: new(orm.Date(orm.NewDate(2011, 2, 13))), F7: new(string("A")), F8: new(orm.Date(orm.NewDate(1963, 2, 8))), F11: 5, F12: 0, F13: new(orm.Date(orm.NewDate(2044, 2, 10)))}, {Ka: "k3", Kb: 2, F0: uuid.NewV7(), F1: "54", F2: 9223372036854775807, F3: new(float64(0)), F5: "ก", F7: new(string("it's")), F8: new(orm.Date(orm.NewDate(1935, 2, 3))), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 1})), F10: new(int64(9223372036854775807)), F11: 0, F12: 0}, {Ka: "k3", Kb: 3, F0: uuid.NewV7(), F1: "it's", F2: -9223372036854775808, F3: new(float64(1.5)), F4: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 491303000, time.UTC))), F5: "ข ค", F7: new(string("it's")), F10: new(int64(-9223372036854775808)), F11: 0, F12: 4294967295, F13: new(orm.Date(orm.NewDate(2002, 2, 15)))}})},
	{randStep([]Rand65V0{{F0: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 847937000, time.UTC))), F1: -1, F2: []byte{0, 255, 6}}, {F1: -7, F2: []byte{0, 255, 218}}, {F1: 5, F2: []byte{0, 255, 22}}}), randStep([]Rand65V1{{F1: -4, F2: []byte{0, 255, 175}, F4: new(int16(-32768)), F6: new(orm.Date(orm.NewDate(1995, 2, 5)))}, {F0: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 426948000, time.UTC))), F1: -7, F2: []byte{0, 255, 95}, F3: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 202418000, time.UTC))), F5: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 367757000, time.UTC))), F6: new(orm.Date(orm.NewDate(1993, 2, 11)))}, {F1: 1, F2: []byte{0, 255, 100}, F3: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 894908000, time.UTC))), F5: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 810407000, time.UTC))), F6: new(orm.Date(orm.NewDate(1926, 2, 6)))}}), randStep([]Rand65V2{{F0: new(time.Time(time.Date(2008, 3, 4, 5, 6, 7, 342796000, time.UTC))), F1: 5, F2: []byte{0, 255, 133}, F3: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 902075000, time.UTC))), F5: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 745576000, time.UTC))), F6: new(orm.Date(orm.NewDate(1993, 2, 1))), F7: -6, F8: "a", F9: 0}, {F1: 7, F2: []byte{0, 255, 189}, F3: new(time.Time(time.Date(1999, 3, 4, 5, 6, 7, 387608000, time.UTC))), F4: new(int16(-32768)), F6: new(orm.Date(orm.NewDate(2073, 2, 4))), F7: 1, F8: "a", F9: -2.25}, {F0: new(time.Time(time.Date(1992, 3, 4, 5, 6, 7, 778347000, time.UTC))), F1: 6, F2: []byte{0, 255, 221}, F5: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 177164000, time.UTC))), F7: -2, F8: "b", F9: 1.5}}), randStep([]Rand65V3{{F0: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 272004000, time.UTC))), F1: 1, F2: []byte{0, 255, 53}, F5: new(time.Time(time.Date(1987, 3, 4, 5, 6, 7, 806114000, time.UTC))), F7: 3, F8: "b", F9: 0, F13: 0}, {F1: 5, F2: []byte{0, 255, 81}, F3: new(time.Time(time.Date(2031, 3, 4, 5, 6, 7, 424774000, time.UTC))), F4: new(int16(0)), F5: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 201962000, time.UTC))), F6: new(orm.Date(orm.NewDate(1991, 2, 4))), F7: -3, F8: "b", F9: -2.25, F13: 0}, {F1: 5, F2: []byte{0, 255, 192}, F3: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 133913000, time.UTC))), F4: new(int16(0)), F7: 7, F8: "a", F9: 1.5, F10: new(bool(false)), F13: 0}})},
	{randStep([]Rand66V0{{Ka: "k0", Kb: 1, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F1: uuid.NewV7()}, {Ka: "k0", Kb: 2, F1: uuid.NewV7()}, {Ka: "k0", Kb: 3, F1: uuid.NewV7()}}), randStep([]Rand66V1{{Ka: "k1", Kb: 1, F1: uuid.NewV7(), F2: new(time.Time(time.Date(1990, 3, 4, 5, 6, 7, 585630000, time.UTC))), F3: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 2, F1: uuid.NewV7(), F3: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k1", Kb: 3, F1: uuid.NewV7(), F3: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand66V2{{Ka: "k2", Kb: 1, F1: uuid.NewV7(), F2: new(time.Time(time.Date(2037, 3, 4, 5, 6, 7, 678961000, time.UTC))), F4: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 898325000, time.UTC)))}, {Ka: "k2", Kb: 2, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F1: uuid.NewV7(), F3: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 3, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F1: uuid.NewV7(), F2: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 749969000, time.UTC))), F3: new(uuid.UUID(uuid.NewV7())), F4: new(time.Time(time.Date(2022, 3, 4, 5, 6, 7, 143000, time.UTC)))}}), randStep([]Rand66V3{{Ka: "k3", Kb: 1, F1: uuid.NewV7(), F2: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 285643000, time.UTC))), F3: new(uuid.UUID(uuid.NewV7())), F4: new(time.Time(time.Date(1982, 3, 4, 5, 6, 7, 110757000, time.UTC))), F5: new(float64(0)), F6: "ก ไก่", F7: 32767}, {Ka: "k3", Kb: 2, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F1: uuid.NewV7(), F2: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 588838000, time.UTC))), F5: new(float64(-2.25)), F6: "it's", F7: -32768}, {Ka: "k3", Kb: 3, F0: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F1: uuid.NewV7(), F3: new(uuid.UUID(uuid.NewV7())), F5: new(float64(1.5)), F6: "a", F7: 0}})},
	{randStep([]Rand67V0{{Ka: "k0", Kb: 1, F0: 0, F1: -3, F2: 0, F4: 0}, {Ka: "k0", Kb: 2, F0: 0, F1: -3, F2: -32768, F3: new(int32(1)), F4: 0}, {Ka: "k0", Kb: 3, F0: 1.5, F1: -3, F2: 32767, F3: new(int32(7)), F4: 0}}), randStep([]Rand67V1{{Ka: "k1", Kb: 1, F0: 1e+300, F1: 2, F2: -32768, F4: 0, F5: -3, F6: new(float64(1e+300))}, {Ka: "k1", Kb: 2, F0: -2.25, F1: -3, F2: 0, F3: new(int32(-5)), F4: 0, F5: -9, F6: new(float64(1e+300))}, {Ka: "k1", Kb: 3, F0: -2.25, F1: -3, F2: 32767, F3: new(int32(9)), F4: 0, F5: 7}}), randStep([]Rand67V2{{Ka: "k2", Kb: 1, F0: 1.5, F1: -3, F2: -32768, F3: new(int32(5)), F4: 0, F5: 4, F7: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 775606000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 2, F0: -2.25, F1: -3, F2: -32768, F3: new(int32(1)), F4: 4294967295, F5: 8, F6: new(float64(1e+300)), F8: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 3, F0: 0, F1: 1, F2: -32768, F4: 0, F5: -5, F7: new(time.Time(time.Date(2016, 3, 4, 5, 6, 7, 172690000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand67V3{{Ka: "k3", Kb: 1, F0: 0, F1: 1, F2: -32768, F3: new(int32(8)), F4: 0, F5: -5, F9: new(orm.Date(orm.NewDate(2022, 2, 4))), F10: -3, F11: new(int16(-32768))}, {Ka: "k3", Kb: 2, F0: 1.5, F1: 2, F2: 32767, F3: new(int32(-4)), F4: 0, F5: 4, F6: new(float64(-2.25)), F7: new(time.Time(time.Date(1981, 3, 4, 5, 6, 7, 683199000, time.UTC))), F10: -3}, {Ka: "k3", Kb: 3, F0: 1.5, F1: 1, F2: 32767, F3: new(int32(1)), F4: 0, F5: 6, F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.Date(orm.NewDate(2055, 2, 1))), F10: 1, F11: new(int16(32767))}})},
	{randStep([]Rand68V0{{ID: uuid.NewV7(), F0: time.Date(1979, 3, 4, 5, 6, 7, 19165000, time.UTC), F1: []byte{0, 255, 227}}, {ID: uuid.NewV7(), F0: time.Date(2036, 3, 4, 5, 6, 7, 301317000, time.UTC), F1: []byte{0, 255, 249}}, {ID: uuid.NewV7(), F0: time.Date(2004, 3, 4, 5, 6, 7, 926818000, time.UTC), F1: []byte{0, 255, 98}}}), randStep([]Rand68V1{{ID: uuid.NewV7(), F0: time.Date(2013, 3, 4, 5, 6, 7, 522776000, time.UTC), F1: []byte{0, 255, 101}, F2: true, F3: 32767, F4: -32768, F5: 0}, {ID: uuid.NewV7(), F0: time.Date(2014, 3, 4, 5, 6, 7, 13362000, time.UTC), F1: []byte{0, 255, 65}, F2: true, F3: 0, F4: 32767, F5: 4294967295}, {ID: uuid.NewV7(), F0: time.Date(2035, 3, 4, 5, 6, 7, 910257000, time.UTC), F1: []byte{0, 255, 86}, F2: false, F3: -32768, F4: 0, F5: 4294967295}}), randStep([]Rand68V2{{ID: uuid.NewV7(), F0: time.Date(2010, 3, 4, 5, 6, 7, 241130000, time.UTC), F1: []byte{0, 255, 143}, F2: true, F3: -32768, F4: 32767, F5: 4294967295, F6: new(bool(false)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {ID: uuid.NewV7(), F0: time.Date(1990, 3, 4, 5, 6, 7, 40798000, time.UTC), F1: []byte{0, 255, 62}, F2: true, F3: -32768, F4: -32768, F5: 4294967295, F6: new(bool(true))}, {ID: uuid.NewV7(), F0: time.Date(1979, 3, 4, 5, 6, 7, 555719000, time.UTC), F1: []byte{0, 255, 243}, F2: false, F3: 32767, F4: 0, F5: 0, F8: new(time.Time(time.Date(1974, 3, 4, 5, 6, 7, 451145000, time.UTC)))}}), randStep([]Rand68V3{{ID: uuid.NewV7(), F0: time.Date(1981, 3, 4, 5, 6, 7, 78784000, time.UTC), F1: []byte{0, 255, 85}, F2: false, F3: -32768, F4: 32767, F5: 0, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 110925000, time.UTC))), F9: 5, F10: 4294967295, F12: "it's"}, {ID: uuid.NewV7(), F0: time.Date(1997, 3, 4, 5, 6, 7, 824624000, time.UTC), F1: []byte{0, 255, 30}, F2: false, F3: 0, F4: -32768, F5: 0, F6: new(bool(false)), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F9: 0, F10: 0, F11: new(float64(1.5)), F12: "a"}, {ID: uuid.NewV7(), F0: time.Date(2008, 3, 4, 5, 6, 7, 854115000, time.UTC), F1: []byte{0, 255, 151}, F2: false, F3: 0, F4: 0, F5: 0, F6: new(bool(true)), F8: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 426630000, time.UTC))), F9: -9223372036854775808, F10: 0, F12: "a "}})},
	{randStep([]Rand69V0{{ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 6}), F3: 0}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: orm.NewJSON(map[string]int{"a": 6}), F2: new(int64(0)), F3: 0}, {ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 2}), F2: new(int64(0)), F3: 4294967295}}), randStep([]Rand69V1{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: orm.NewJSON(map[string]int{"a": 1}), F2: new(int64(0)), F3: 0, F4: 0, F5: -2, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}, {ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 4}), F2: new(int64(9223372036854775807)), F3: 4294967295, F4: 4294967295, F5: -1, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F7: new(int16(2))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: orm.NewJSON(map[string]int{"a": 0}), F2: new(int64(-9223372036854775808)), F3: 4294967295, F4: 4294967295, F5: 6}}), randStep([]Rand69V2{{ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 5}), F3: 4294967295, F4: 4294967295, F5: 7, F9: 1}, {ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 8}), F2: new(int64(-9223372036854775808)), F3: 0, F4: 0, F5: 8, F7: new(int16(1)), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F9: 2, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 6}))}, {ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 4}), F3: 0, F4: 0, F5: 1, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F9: -3}}), randStep([]Rand69V3{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: orm.NewJSON(map[string]int{"a": 2}), F2: new(int64(0)), F3: 0, F4: 0, F5: 3, F9: -3, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 6})), F11: -8}, {ID: uuid.NewV7(), F1: orm.NewJSON(map[string]int{"a": 7}), F2: new(int64(0)), F3: 4294967295, F4: 0, F5: -3, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F8: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F9: 1, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 2})), F11: 9}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: orm.NewJSON(map[string]int{"a": 3}), F3: 4294967295, F4: 0, F5: -3, F7: new(int16(2)), F9: -3, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 2})), F11: -3}})},
	{randStep([]Rand70V0{{Ka: "k0", Kb: 1, F0: orm.NewJSON(map[string]int{"a": 4}), F1: 32767, F2: time.Date(2006, 3, 4, 5, 6, 7, 75411000, time.UTC), F4: orm.NewJSON(map[string]int{"a": 0})}, {Ka: "k0", Kb: 2, F0: orm.NewJSON(map[string]int{"a": 5}), F1: -32768, F2: time.Date(1991, 3, 4, 5, 6, 7, 881216000, time.UTC), F3: new(int64(9223372036854775807)), F4: orm.NewJSON(map[string]int{"a": 8})}, {Ka: "k0", Kb: 3, F0: orm.NewJSON(map[string]int{"a": 3}), F1: 32767, F2: time.Date(2014, 3, 4, 5, 6, 7, 559506000, time.UTC), F3: new(int64(5)), F4: orm.NewJSON(map[string]int{"a": 3})}}), randStep([]Rand70V1{{Ka: "k1", Kb: 1, F0: orm.NewJSON(map[string]int{"a": 9}), F1: 32767, F2: time.Date(2030, 3, 4, 5, 6, 7, 352920000, time.UTC), F3: new(int64(0)), F4: orm.NewJSON(map[string]int{"a": 1}), F5: new(float64(-2.25)), F6: new(time.Time(time.Date(1973, 3, 4, 5, 6, 7, 270077000, time.UTC)))}, {Ka: "k1", Kb: 2, F0: orm.NewJSON(map[string]int{"a": 8}), F1: -32768, F2: time.Date(1978, 3, 4, 5, 6, 7, 596156000, time.UTC), F3: new(int64(9223372036854775807)), F4: orm.NewJSON(map[string]int{"a": 2}), F6: new(time.Time(time.Date(2031, 3, 4, 5, 6, 7, 284296000, time.UTC)))}, {Ka: "k1", Kb: 3, F0: orm.NewJSON(map[string]int{"a": 8}), F1: 0, F2: time.Date(2021, 3, 4, 5, 6, 7, 913943000, time.UTC), F4: orm.NewJSON(map[string]int{"a": 4}), F5: new(float64(1e+300)), F6: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 701178000, time.UTC)))}}), randStep([]Rand70V2{{Ka: "k2", Kb: 1, F0: orm.NewJSON(map[string]int{"a": 1}), F1: -32768, F2: time.Date(1990, 3, 4, 5, 6, 7, 996184000, time.UTC), F3: new(int64(9223372036854775807)), F4: orm.NewJSON(map[string]int{"a": 1}), F6: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 230483000, time.UTC)))}, {Ka: "k2", Kb: 2, F0: orm.NewJSON(map[string]int{"a": 4}), F1: 0, F2: time.Date(1974, 3, 4, 5, 6, 7, 523609000, time.UTC), F3: new(int64(0)), F4: orm.NewJSON(map[string]int{"a": 4})}, {Ka: "k2", Kb: 3, F0: orm.NewJSON(map[string]int{"a": 0}), F1: -32768, F2: time.Date(2024, 3, 4, 5, 6, 7, 993786000, time.UTC), F4: orm.NewJSON(map[string]int{"a": 2}), F5: new(float64(1e+300))}}), randStep([]Rand70V3{{Ka: "k3", Kb: 1, F0: orm.NewJSON(map[string]int{"a": 9}), F1: 0, F2: time.Date(1976, 3, 4, 5, 6, 7, 250465000, time.UTC), F3: new(int64(-9223372036854775808)), F4: orm.NewJSON(map[string]int{"a": 1}), F5: new(float64(-2.25)), F6: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 523878000, time.UTC)))}, {Ka: "k3", Kb: 2, F0: orm.NewJSON(map[string]int{"a": 5}), F1: -32768, F2: time.Date(1985, 3, 4, 5, 6, 7, 273249000, time.UTC), F3: new(int64(0)), F4: orm.NewJSON(map[string]int{"a": 3}), F5: new(float64(1e+300)), F6: new(time.Time(time.Date(1992, 3, 4, 5, 6, 7, 234838000, time.UTC)))}, {Ka: "k3", Kb: 3, F0: orm.NewJSON(map[string]int{"a": 0}), F1: 0, F2: time.Date(2010, 3, 4, 5, 6, 7, 89883000, time.UTC), F4: orm.NewJSON(map[string]int{"a": 1}), F5: new(float64(-2.25)), F6: new(time.Time(time.Date(2017, 3, 4, 5, 6, 7, 589764000, time.UTC))), F8: new(int64(9223372036854775807))}})},
	{randStep([]Rand71V0{{ID: uuid.NewV7(), F0: 7, F1: time.Date(1978, 3, 4, 5, 6, 7, 972536000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 0}), F3: uuid.NewV7(), F4: uuid.NewV7()}, {ID: uuid.NewV7(), F0: 8, F1: time.Date(2003, 3, 4, 5, 6, 7, 327579000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 1}), F3: uuid.NewV7(), F4: uuid.NewV7()}, {ID: uuid.NewV7(), F0: -4, F1: time.Date(1971, 3, 4, 5, 6, 7, 954041000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 9}), F3: uuid.NewV7(), F4: uuid.NewV7()}}), randStep([]Rand71V1{{ID: uuid.NewV7(), F0: 0, F1: time.Date(1976, 3, 4, 5, 6, 7, 926861000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 0}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 0}, {ID: uuid.NewV7(), F0: -9, F1: time.Date(2034, 3, 4, 5, 6, 7, 597125000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 1}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 1e+300}, {ID: uuid.NewV7(), F0: -1, F1: time.Date(2021, 3, 4, 5, 6, 7, 954413000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 7}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 0}}), randStep([]Rand71V2{{ID: uuid.NewV7(), F0: -2, F1: time.Date(1991, 3, 4, 5, 6, 7, 803103000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 2}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 0, F6: new(orm.Date(orm.NewDate(1964, 2, 11)))}, {ID: uuid.NewV7(), F0: 7, F1: time.Date(1996, 3, 4, 5, 6, 7, 295115000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 0}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: -2.25, F6: new(orm.Date(orm.NewDate(2007, 2, 9)))}, {ID: uuid.NewV7(), F0: 2, F1: time.Date(2026, 3, 4, 5, 6, 7, 670578000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 7}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: -2.25}}), randStep([]Rand71V3{{ID: uuid.NewV7(), F0: 4, F1: time.Date(2019, 3, 4, 5, 6, 7, 893032000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 6}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: -2.25, F6: new(orm.Date(orm.NewDate(2025, 2, 21))), F7: 1, F8: "\\", F9: 32767}, {ID: uuid.NewV7(), F0: 6, F1: time.Date(1975, 3, 4, 5, 6, 7, 677522000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 8}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 1e+300, F7: 2, F8: "\\", F9: -32768}, {ID: uuid.NewV7(), F0: -4, F1: time.Date(1998, 3, 4, 5, 6, 7, 358397000, time.UTC), F2: orm.NewJSON(map[string]int{"a": 3}), F3: uuid.NewV7(), F4: uuid.NewV7(), F5: 1e+300, F7: -3, F8: "A", F9: 0, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 0}))}})},
	{randStep([]Rand72V0{{ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(1911, 2, 8), F2: uuid.NewV7(), F3: -3}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2090, 2, 22), F2: uuid.NewV7(), F3: 1}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1928, 2, 12), F2: uuid.NewV7(), F3: -3}}), randStep([]Rand72V1{{ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1920, 2, 16), F2: uuid.NewV7(), F3: -3, F4: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 848168000, time.UTC))), F5: 0, F6: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 629744000, time.UTC))), F7: new(orm.Date(orm.NewDate(2046, 2, 19)))}, {ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(1971, 2, 17), F2: uuid.NewV7(), F3: 2, F4: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 274012000, time.UTC))), F5: -2.25, F7: new(orm.Date(orm.NewDate(1909, 2, 24)))}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2051, 2, 23), F2: uuid.NewV7(), F3: 1, F4: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 737046000, time.UTC))), F5: -2.25, F6: new(time.Time(time.Date(1983, 3, 4, 5, 6, 7, 260408000, time.UTC)))}}), randStep([]Rand72V2{{ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(1942, 2, 15), F2: uuid.NewV7(), F3: 2, F4: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 895731000, time.UTC))), F5: -2.25, F6: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 842503000, time.UTC))), F8: new(string("b")), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 0})), F10: 0}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(2002, 2, 8), F2: uuid.NewV7(), F3: 2, F4: new(time.Time(time.Date(1985, 3, 4, 5, 6, 7, 177470000, time.UTC))), F5: 1e+300, F6: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 440257000, time.UTC))), F7: new(orm.Date(orm.NewDate(1927, 2, 27))), F8: new(string("b")), F10: 0}, {ID: uuid.NewV7(), F0: 0, F1: orm.NewDate(1916, 2, 11), F2: uuid.NewV7(), F3: 1, F4: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 733716000, time.UTC))), F5: 0, F8: new(string("a")), F10: 4294967295}}), randStep([]Rand72V3{{ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(1944, 2, 17), F2: uuid.NewV7(), F3: 1, F4: new(time.Time(time.Date(1974, 3, 4, 5, 6, 7, 190045000, time.UTC))), F5: 1e+300, F6: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 539187000, time.UTC))), F7: new(orm.Date(orm.NewDate(1982, 2, 4))), F8: new(string("a")), F10: 4294967295, F11: false}, {ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(2061, 2, 4), F2: uuid.NewV7(), F3: 1, F4: new(time.Time(time.Date(1996, 3, 4, 5, 6, 7, 105427000, time.UTC))), F5: -2.25, F7: new(orm.Date(orm.NewDate(2052, 2, 19))), F8: new(string("a")), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 0})), F10: 0, F11: true}, {ID: uuid.NewV7(), F0: 4294967295, F1: orm.NewDate(2060, 2, 23), F2: uuid.NewV7(), F3: 2, F5: -2.25, F6: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 476986000, time.UTC))), F7: new(orm.Date(orm.NewDate(1910, 2, 12))), F8: new(string("a")), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 8})), F10: 0, F11: false}})},
	{randStep([]Rand73V0{{F0: 4294967295, F1: 1e+300, F2: orm.TimeOfDay{Hour: 6, Microsecond: 7}, F3: true}, {F0: 0, F1: 1e+300, F2: orm.TimeOfDay{Hour: 6, Microsecond: 6}, F3: true}, {F0: 4294967295, F1: 1e+300, F2: orm.TimeOfDay{Hour: 17, Microsecond: 3}, F3: false}}), randStep([]Rand73V1{{F0: 4294967295, F1: -2.25, F2: orm.TimeOfDay{Hour: 10, Microsecond: 8}, F3: false, F4: 1e+300, F5: new(string("a ")), F6: new(int64(-9223372036854775808))}, {F0: 0, F1: 0, F2: orm.TimeOfDay{Hour: 15, Microsecond: 5}, F3: true, F4: 0}, {F0: 4294967295, F1: 1.5, F2: orm.TimeOfDay{Hour: 21, Microsecond: 6}, F3: false, F4: 1e+300, F5: new(string("A")), F6: new(int64(9223372036854775807))}}), randStep([]Rand73V2{{F0: 0, F1: 1e+300, F2: orm.TimeOfDay{Hour: 6, Microsecond: 8}, F3: true, F4: 1e+300, F7: -32768, F8: -32768}, {F0: 0, F1: 1e+300, F2: orm.TimeOfDay{Hour: 7, Microsecond: 6}, F3: true, F4: 0, F5: new(string("")), F7: 0, F8: 0}, {F0: 4294967295, F1: -2.25, F2: orm.TimeOfDay{Hour: 9, Microsecond: 3}, F3: true, F4: 0, F5: new(string("a")), F6: new(int64(-9223372036854775808)), F7: 32767, F8: 32767}}), randStep([]Rand73V3{{F0: 4294967295, F1: 1e+300, F2: orm.TimeOfDay{Hour: 18, Microsecond: 8}, F3: true, F4: 0, F5: new(string("A")), F6: new(int64(5)), F7: -32768, F8: 0, F9: new(int64(-9223372036854775808)), F10: 5}, {F0: 4294967295, F1: 1e+300, F2: orm.TimeOfDay{Hour: 2, Microsecond: 9}, F3: false, F4: 1.5, F5: new(string("A")), F7: 32767, F8: -32768, F9: new(int64(0)), F10: 9223372036854775807, F11: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 709592000, time.UTC)))}, {F0: 0, F1: -2.25, F2: orm.TimeOfDay{Hour: 15, Microsecond: 9}, F3: true, F4: 0, F6: new(int64(5)), F7: -32768, F8: 0, F9: new(int64(5)), F10: -9223372036854775808, F11: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 46063000, time.UTC)))}})},
	{randStep([]Rand74V0{{F0: 0, F1: 32767, F2: -32768, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 4}))}, {F0: 0, F1: 0, F2: 32767, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 9})), F4: new(int64(-9223372036854775808))}, {F0: 32767, F1: -32768, F2: 0, F4: new(int64(0))}}), randStep([]Rand74V1{{F0: 0, F1: 32767, F2: -32768, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 9})), F5: new(orm.Date(orm.NewDate(1936, 2, 18))), F7: new(uuid.UUID(uuid.NewV7())), F8: new(bool(true))}, {F0: 32767, F1: 32767, F2: -32768, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 4})), F4: new(int64(-9223372036854775808)), F5: new(orm.Date(orm.NewDate(2082, 2, 12))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 6})), F7: new(uuid.UUID(uuid.NewV7()))}, {F0: 32767, F1: 0, F2: -32768, F4: new(int64(-9223372036854775808)), F5: new(orm.Date(orm.NewDate(1966, 2, 20))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 8})), F7: new(uuid.UUID(uuid.NewV7())), F8: new(bool(true))}}), randStep([]Rand74V2{{F0: 32767, F1: 32767, F2: 32767, F4: new(int64(0)), F5: new(orm.Date(orm.NewDate(1936, 2, 16))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 2})), F8: new(bool(true)), F9: new(float64(0)), F10: new(int32(-6)), F11: new(orm.Date(orm.NewDate(1924, 2, 27)))}, {F0: 32767, F1: 32767, F2: 32767, F4: new(int64(5)), F5: new(orm.Date(orm.NewDate(2037, 2, 13))), F9: new(float64(-2.25)), F10: new(int32(1)), F11: new(orm.Date(orm.NewDate(1968, 2, 12)))}, {F0: 0, F1: -32768, F2: 0, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 7})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 7})), F8: new(bool(true)), F9: new(float64(1.5)), F10: new(int32(0)), F11: new(orm.Date(orm.NewDate(1996, 2, 2)))}}), randStep([]Rand74V3{{F0: 32767, F1: 32767, F2: 32767, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 3})), F7: new(uuid.UUID(uuid.NewV7())), F8: new(bool(true)), F9: new(float64(1.5)), F11: new(orm.Date(orm.NewDate(1943, 2, 7))), F13: new(orm.Date(orm.NewDate(1942, 2, 28)))}, {F0: 0, F1: 0, F2: 32767, F5: new(orm.Date(orm.NewDate(1995, 2, 2))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 9})), F8: new(bool(false)), F10: new(int32(2)), F11: new(orm.Date(orm.NewDate(2069, 2, 23))), F12: new(string("A"))}, {F0: 0, F1: 0, F2: -32768, F4: new(int64(-9223372036854775808)), F7: new(uuid.UUID(uuid.NewV7())), F8: new(bool(true)), F9: new(float64(-2.25)), F11: new(orm.Date(orm.NewDate(2062, 2, 12))), F12: new(string("")), F13: new(orm.Date(orm.NewDate(1994, 2, 22)))}})},
	{randStep([]Rand75V0{{Ka: "k0", Kb: 1, F0: new(bool(false)), F1: 1e+300, F2: false, F3: orm.NewJSON(map[string]int{"a": 7}), F4: 4294967295}, {Ka: "k0", Kb: 2, F1: 0, F2: true, F3: orm.NewJSON(map[string]int{"a": 3}), F4: 0}, {Ka: "k0", Kb: 3, F1: -2.25, F2: false, F3: orm.NewJSON(map[string]int{"a": 1}), F4: 0}}), randStep([]Rand75V1{{Ka: "k1", Kb: 1, F0: new(bool(false)), F1: 0, F2: true, F3: orm.NewJSON(map[string]int{"a": 9}), F4: 4294967295}, {Ka: "k1", Kb: 2, F1: -2.25, F2: false, F3: orm.NewJSON(map[string]int{"a": 6}), F4: 4294967295, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 6}))}, {Ka: "k1", Kb: 3, F0: new(bool(false)), F1: 0, F2: false, F3: orm.NewJSON(map[string]int{"a": 7}), F4: 4294967295, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 7}))}}), randStep([]Rand75V2{{Ka: "k2", Kb: 1, F0: new(bool(true)), F1: -2.25, F2: true, F3: orm.NewJSON(map[string]int{"a": 4}), F4: 4294967295, F6: -32768, F7: -9223372036854775808}, {Ka: "k2", Kb: 2, F1: 0, F2: true, F3: orm.NewJSON(map[string]int{"a": 3}), F4: 0, F6: 32767, F7: 5}, {Ka: "k2", Kb: 3, F1: 1.5, F2: true, F3: orm.NewJSON(map[string]int{"a": 0}), F4: 4294967295, F6: 32767, F7: -9223372036854775808}}), randStep([]Rand75V3{{Ka: "k3", Kb: 1, F0: new(bool(true)), F1: 1e+300, F2: false, F3: orm.NewJSON(map[string]int{"a": 2}), F4: 4294967295, F6: -32768, F7: 5}, {Ka: "k3", Kb: 2, F1: 1.5, F2: true, F3: orm.NewJSON(map[string]int{"a": 2}), F4: 4294967295, F6: -32768, F7: 0, F8: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k3", Kb: 3, F0: new(bool(true)), F1: 1.5, F2: true, F3: orm.NewJSON(map[string]int{"a": 5}), F4: 4294967295, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 1})), F6: 32767, F7: 9223372036854775807, F8: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand76V0{{F0: []byte{0, 255, 255}, F1: orm.NewJSON(map[string]int{"a": 2}), F2: orm.NewDate(2076, 2, 14), F3: false, F4: false}, {F0: []byte{0, 255, 193}, F1: orm.NewJSON(map[string]int{"a": 2}), F2: orm.NewDate(1978, 2, 15), F3: true, F4: false}, {F0: []byte{0, 255, 136}, F1: orm.NewJSON(map[string]int{"a": 7}), F2: orm.NewDate(1991, 2, 26), F3: false, F4: false}}), randStep([]Rand76V1{{F0: []byte{0, 255, 88}, F1: orm.NewJSON(map[string]int{"a": 4}), F2: orm.NewDate(1982, 2, 19), F3: false, F4: true, F6: 1.5}, {F0: []byte{0, 255, 159}, F1: orm.NewJSON(map[string]int{"a": 8}), F2: orm.NewDate(1916, 2, 24), F3: true, F4: false, F5: new(uint32(4294967295)), F6: 1.5}, {F0: []byte{0, 255, 204}, F1: orm.NewJSON(map[string]int{"a": 1}), F2: orm.NewDate(1943, 2, 3), F3: false, F4: true, F6: -2.25}}), randStep([]Rand76V2{{F0: []byte{0, 255, 48}, F1: orm.NewJSON(map[string]int{"a": 8}), F2: orm.NewDate(1956, 2, 22), F3: true, F4: false, F6: 1e+300, F8: -9223372036854775808}, {F0: []byte{0, 255, 163}, F1: orm.NewJSON(map[string]int{"a": 9}), F2: orm.NewDate(2047, 2, 5), F3: true, F4: true, F5: new(uint32(0)), F6: 1e+300, F7: new(int64(-9223372036854775808)), F8: 5}, {F0: []byte{0, 255, 66}, F1: orm.NewJSON(map[string]int{"a": 3}), F2: orm.NewDate(1921, 2, 17), F3: true, F4: true, F5: new(uint32(4294967295)), F6: -2.25, F7: new(int64(9223372036854775807)), F8: 0}}), randStep([]Rand76V3{{F0: []byte{0, 255, 105}, F1: orm.NewJSON(map[string]int{"a": 8}), F2: orm.NewDate(2088, 2, 18), F3: false, F4: false, F5: new(uint32(4294967295)), F6: 0, F7: new(int64(-9223372036854775808)), F8: 0, F9: "A"}, {F0: []byte{0, 255, 65}, F1: orm.NewJSON(map[string]int{"a": 6}), F2: orm.NewDate(1955, 2, 3), F3: true, F4: true, F5: new(uint32(0)), F6: -2.25, F7: new(int64(0)), F8: 0, F9: "ก ไก่", F10: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 347707000, time.UTC)))}, {F0: []byte{0, 255, 69}, F1: orm.NewJSON(map[string]int{"a": 0}), F2: orm.NewDate(2012, 2, 18), F3: false, F4: false, F6: -2.25, F7: new(int64(-9223372036854775808)), F8: 5, F9: "\\", F10: new(time.Time(time.Date(2015, 3, 4, 5, 6, 7, 838498000, time.UTC)))}})},
	{randStep([]Rand77V0{{F0: orm.NewJSON(map[string]int{"a": 0}), F1: []byte{0, 255, 248}, F2: 4294967295}, {F0: orm.NewJSON(map[string]int{"a": 3}), F1: []byte{0, 255, 169}, F2: 0}, {F0: orm.NewJSON(map[string]int{"a": 1}), F1: []byte{0, 255, 190}, F2: 0}}), randStep([]Rand77V1{{F0: orm.NewJSON(map[string]int{"a": 5}), F1: []byte{0, 255, 106}, F2: 4294967295, F3: new(string("x,y")), F4: "ก ไก่"}, {F0: orm.NewJSON(map[string]int{"a": 6}), F1: []byte{0, 255, 137}, F2: 4294967295, F3: new(string("it's")), F4: "ก ไก่"}, {F0: orm.NewJSON(map[string]int{"a": 9}), F1: []byte{0, 255, 135}, F2: 4294967295, F4: "ก ไก่"}}), randStep([]Rand77V2{{F0: orm.NewJSON(map[string]int{"a": 5}), F1: []byte{0, 255, 40}, F2: 4294967295, F3: new(string("x,y")), F4: "98", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 0})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 7})), F7: 4294967295, F8: new(int16(0))}, {F0: orm.NewJSON(map[string]int{"a": 9}), F1: []byte{0, 255, 247}, F2: 0, F3: new(string("it's")), F4: "a ", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 2})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 7})), F7: 4294967295, F8: new(int16(0))}, {F0: orm.NewJSON(map[string]int{"a": 1}), F1: []byte{0, 255, 216}, F2: 4294967295, F3: new(string("x,y")), F4: "a", F7: 4294967295, F8: new(int16(-32768))}}), randStep([]Rand77V3{{F0: orm.NewJSON(map[string]int{"a": 3}), F1: []byte{0, 255, 44}, F2: 4294967295, F4: "75", F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 3})), F7: 4294967295, F8: new(int16(0))}, {F0: orm.NewJSON(map[string]int{"a": 8}), F1: []byte{0, 255, 177}, F2: 0, F3: new(string("it's")), F4: "A", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 2})), F7: 4294967295, F9: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 367879000, time.UTC)))}, {F0: orm.NewJSON(map[string]int{"a": 5}), F1: []byte{0, 255, 6}, F2: 0, F3: new(string("it's")), F4: "it's", F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 6})), F7: 4294967295, F8: new(int16(-32768))}})},
	{randStep([]Rand78V0{{F1: new(bool(true))}, {F0: new(int32(-8))}, {F0: new(int32(-4))}}), randStep([]Rand78V1{{F0: new(int32(8)), F2: new(orm.Date(orm.NewDate(2099, 2, 15))), F3: new(uint32(0)), F4: false}, {F1: new(bool(true)), F2: new(orm.Date(orm.NewDate(1924, 2, 11))), F3: new(uint32(4294967295)), F4: true}, {F0: new(int32(0)), F2: new(orm.Date(orm.NewDate(2004, 2, 21))), F4: true}}), randStep([]Rand78V2{{F1: new(bool(true)), F2: new(orm.Date(orm.NewDate(1940, 2, 19))), F4: false, F6: "", F7: new(int64(0))}, {F0: new(int32(-5)), F4: true, F5: new(string("it's")), F6: "ก ไก่", F8: new(uuid.UUID(uuid.NewV7()))}, {F0: new(int32(0)), F2: new(orm.Date(orm.NewDate(2090, 2, 7))), F3: new(uint32(4294967295)), F4: false, F5: new(string("it's")), F6: "", F7: new(int64(-9223372036854775808))}}), randStep([]Rand78V3{{F1: new(bool(false)), F4: true, F5: new(string("")), F6: "\\", F8: new(uuid.UUID(uuid.NewV7())), F9: 0, F11: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 848389000, time.UTC)))}, {F0: new(int32(1)), F1: new(bool(false)), F2: new(orm.Date(orm.NewDate(2012, 2, 2))), F4: true, F5: new(string("11")), F6: "ก ไก่", F9: -9223372036854775808, F10: new(uuid.UUID(uuid.NewV7())), F11: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 862067000, time.UTC)))}, {F1: new(bool(true)), F3: new(uint32(0)), F4: false, F5: new(string("a")), F6: "", F7: new(int64(-9223372036854775808)), F9: 9223372036854775807, F10: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand79V0{{Ka: "k0", Kb: 1, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 4})}, {Ka: "k0", Kb: 2, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 2})}, {Ka: "k0", Kb: 3, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 9})}}), randStep([]Rand79V1{{Ka: "k1", Kb: 1, F0: 0, F1: orm.NewJSON(map[string]int{"a": 9}), F2: 0}, {Ka: "k1", Kb: 2, F0: 0, F1: orm.NewJSON(map[string]int{"a": 7}), F2: 0}, {Ka: "k1", Kb: 3, F0: 0, F1: orm.NewJSON(map[string]int{"a": 8}), F2: 1.5}}), randStep([]Rand79V2{{Ka: "k2", Kb: 1, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 2}), F2: -2.25, F3: new(float64(0))}, {Ka: "k2", Kb: 2, F0: 0, F1: orm.NewJSON(map[string]int{"a": 7}), F2: -2.25, F3: new(float64(1.5)), F4: new(int16(32767))}, {Ka: "k2", Kb: 3, F0: 0, F1: orm.NewJSON(map[string]int{"a": 5}), F2: 1e+300, F3: new(float64(1e+300))}}), randStep([]Rand79V3{{Ka: "k3", Kb: 1, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 8}), F2: 0, F5: -32768, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 1})), F8: 0}, {Ka: "k3", Kb: 2, F0: 4294967295, F1: orm.NewJSON(map[string]int{"a": 7}), F2: -2.25, F5: 32767, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F8: 4294967295}, {Ka: "k3", Kb: 3, F0: 0, F1: orm.NewJSON(map[string]int{"a": 6}), F2: 1e+300, F3: new(float64(0)), F5: -32768, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 8})), F8: 0}})},
}
