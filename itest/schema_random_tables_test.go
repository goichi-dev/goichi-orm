package itest

import (
	"time"
	"uuid"

	orm "github.com/goichi-dev/goichi-orm"
)

var _ = time.UTC
var _ uuid.UUID

type Rand0V0 struct {
	ID uuid.UUID
	F0 bool     `orm:"primary,default=true"`
	F1 orm.Date `orm:"select,comment='it''s, ok'"`
	F2 int32    `orm:"x"`
	F3 string   `orm:"a1,size=50,default=''"`
	F4 bool     `orm:"row"`
}

func (Rand0V0) TableName() string { return "orm_rand_0" }

type Rand0V1 struct {
	ID uuid.UUID
	F0 bool                      `orm:"primary,default=true,index=ri0_1_idx:desc"`
	F1 orm.Date                  `orm:"select,comment='it''s, ok'"`
	F2 int32                     `orm:"x,index=ri0_1_idx"`
	F3 string                    `orm:"a1,size=50,default=''"`
	F4 bool                      `orm:"row"`
	F5 *orm.JSON[map[string]int] `orm:"order"`
	F6 *orm.TimeOfDay            `orm:"key,index=ri0_1_idx"`
}

func (Rand0V1) TableName() string { return "orm_rand_0" }

type Rand0V2 struct {
	ID uuid.UUID
	F0 bool                      `orm:"primary,default=true,index=ri0_1_idx:desc"`
	F1 orm.Date                  `orm:"select,comment='it''s, ok'"`
	F2 int32                     `orm:"x,index=ri0_1_idx,index=ri0_2_idx"`
	F3 string                    `orm:"a1,size=50,default='',index=ri0_2_idx"`
	F4 bool                      `orm:"row"`
	F5 *orm.JSON[map[string]int] `orm:"order"`
	F6 *orm.TimeOfDay            `orm:"key,index=ri0_1_idx"`
	F7 bool                      `orm:"note"`
	F8 *orm.TimeOfDay            `orm:"rank,comment=50% x; -- y,index=ri0_2_idx:desc"`
}

func (Rand0V2) TableName() string { return "orm_rand_0" }

type Rand0V3 struct {
	ID  uuid.UUID
	F0  bool                      `orm:"primary,default=true,index=ri0_1_idx:desc"`
	F1  orm.Date                  `orm:"select,comment='it''s, ok'"`
	F2  int32                     `orm:"x,index=ri0_1_idx,index=ri0_2_idx,index=ri0_3_idx:desc"`
	F3  string                    `orm:"a1,size=50,default='',index=ri0_2_idx,index=ri0_3_idx"`
	F4  bool                      `orm:"row"`
	F5  *orm.JSON[map[string]int] `orm:"order"`
	F6  *orm.TimeOfDay            `orm:"key,index=ri0_1_idx,index=ri0_3_idx"`
	F7  bool                      `orm:"note"`
	F8  *orm.TimeOfDay            `orm:"rank,comment=50% x; -- y,index=ri0_2_idx:desc"`
	F9  int32                     `orm:"type_,comment=50% x; -- y"`
	F10 float64                   `orm:"ชื่อ_ไทย,default=1.5,comment=ชื่อ: ไทย"`
	F11 *orm.TimeOfDay            `orm:"values"`
}

func (Rand0V3) TableName() string { return "orm_rand_0" }

type Rand1V0 struct {
	ID int64
	F0 uuid.UUID `orm:"key,index=ri1_0_idx"`
	F1 []byte    `orm:"desc"`
	F2 orm.Date  `orm:"check,comment=50% x; -- y"`
	F3 []byte    `orm:"a1"`
	F4 []byte    `orm:"count,comment='it''s, ok'"`
}

func (Rand1V0) TableName() string { return "orm_rand order1" }

type Rand1V1 struct {
	ID int64
	F0 uuid.UUID                 `orm:"key,index=ri1_0_idx"`
	F1 []byte                    `orm:"desc"`
	F2 orm.Date                  `orm:"check,comment=50% x; -- y,index=ri1_1_idx"`
	F3 []byte                    `orm:"a1"`
	F4 []byte                    `orm:"count,comment='it''s, ok'"`
	F5 *orm.JSON[map[string]int] `orm:"สถานะ"`
}

func (Rand1V1) TableName() string { return "orm_rand order1" }

type Rand1V2 struct {
	ID int64
	F0 uuid.UUID                 `orm:"key,index=ri1_0_idx,index=ri1_2_idx:desc"`
	F1 []byte                    `orm:"desc"`
	F2 orm.Date                  `orm:"check,comment=50% x; -- y,index=ri1_1_idx,index=ri1_2_idx:desc"`
	F3 []byte                    `orm:"a1"`
	F4 []byte                    `orm:"count,comment='it''s, ok'"`
	F5 *orm.JSON[map[string]int] `orm:"สถานะ"`
	F6 int64                     `orm:"rank,index=ri1_2_idx"`
	F7 float64                   `orm:"name"`
	F8 *uint32                   `orm:"select"`
	F9 *orm.JSON[map[string]int] `orm:"Mixed"`
}

func (Rand1V2) TableName() string { return "orm_rand order1" }

type Rand1V3 struct {
	ID  int64
	F0  uuid.UUID                 `orm:"key,index=ri1_0_idx,index=ri1_2_idx:desc"`
	F1  []byte                    `orm:"desc"`
	F2  orm.Date                  `orm:"check,comment=50% x; -- y,index=ri1_1_idx,index=ri1_2_idx:desc"`
	F3  []byte                    `orm:"a1"`
	F4  []byte                    `orm:"count,comment='it''s, ok'"`
	F5  *orm.JSON[map[string]int] `orm:"สถานะ"`
	F6  int64                     `orm:"rank,index=ri1_2_idx"`
	F7  float64                   `orm:"name"`
	F8  *uint32                   `orm:"select,index=ri1_3_idx"`
	F9  *orm.JSON[map[string]int] `orm:"Mixed"`
	F10 *time.Time                `orm:"HOSP"`
	F11 *bool                     `orm:"values"`
}

func (Rand1V3) TableName() string { return "orm_rand order1" }

type Rand2V0 struct {
	ID int64
	F0 []byte  `orm:"user,comment='it''s, ok'"`
	F1 *uint32 `orm:"primary,comment=ชื่อ: ไทย"`
	F2 *bool   `orm:"select,comment=50% x; -- y"`
}

func (Rand2V0) TableName() string { return "orm_rand_2" }

type Rand2V1 struct {
	ID int64
	F0 []byte     `orm:"user,comment='it''s, ok'"`
	F1 *uint32    `orm:"primary,comment=ชื่อ: ไทย,index=ri2_1_idx"`
	F2 *bool      `orm:"select,comment=50% x; -- y"`
	F3 int32      `orm:"row,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri2_1_idx"`
	F4 int16      `orm:"size_"`
	F5 float64    `orm:"HOSP,default=-0.25,comment=50% x; -- y"`
	F6 *uuid.UUID `orm:"check,index=ri2_1_idx"`
}

func (Rand2V1) TableName() string { return "orm_rand_2" }

type Rand2V2 struct {
	ID int64
	F0 []byte     `orm:"user,comment='it''s, ok'"`
	F1 *uint32    `orm:"primary,comment=ชื่อ: ไทย,index=ri2_1_idx"`
	F2 *bool      `orm:"select,comment=50% x; -- y"`
	F3 int32      `orm:"row,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri2_1_idx"`
	F4 int16      `orm:"size_"`
	F5 float64    `orm:"HOSP,default=-0.25,comment=50% x; -- y"`
	F6 *uuid.UUID `orm:"check,index=ri2_1_idx"`
	F7 string     `orm:"group,enum='it''s' 'x,y',default='it''s'"`
	F8 bool       `orm:"desc,comment='a ? $1 @b'"`
}

func (Rand2V2) TableName() string { return "orm_rand_2" }

type Rand2V3 struct {
	ID  int64
	F0  []byte                    `orm:"user,comment='it''s, ok'"`
	F1  *uint32                   `orm:"primary,comment=ชื่อ: ไทย,index=ri2_1_idx,index=ri2_3_idx"`
	F2  *bool                     `orm:"select,comment=50% x; -- y"`
	F3  int32                     `orm:"row,oneof=1 2 -3,default=2,comment=50% x; -- y,index=ri2_1_idx"`
	F4  int16                     `orm:"size_,index=ri2_3_idx"`
	F5  float64                   `orm:"HOSP,default=-0.25,comment=50% x; -- y"`
	F6  *uuid.UUID                `orm:"check,index=ri2_1_idx"`
	F7  string                    `orm:"group,enum='it''s' 'x,y',default='it''s'"`
	F8  bool                      `orm:"desc,comment='a ? $1 @b',index=ri2_3_idx"`
	F9  *uuid.UUID                `orm:"key"`
	F10 *orm.JSON[map[string]int] `orm:"type_,comment=ชื่อ: ไทย"`
	F11 *time.Time                `orm:"order"`
}

func (Rand2V3) TableName() string { return "orm_rand_2" }

type Rand3V0 struct {
	ID int64
	F0 *orm.Date `orm:"สถานะ,index=ri3_0_idx"`
	F1 int32     `orm:"note"`
	F2 *int32    `orm:"user,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F3 float64   `orm:"Mixed,comment='a ? $1 @b'"`
	F4 string    `orm:"order,size=20,index=ri3_0_idx"`
}

func (Rand3V0) TableName() string { return "orm_rand_3" }

type Rand3V1 struct {
	ID int64
	F0 *orm.Date `orm:"สถานะ,index=ri3_0_idx"`
	F1 int32     `orm:"note"`
	F2 *int32    `orm:"user,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F3 float64   `orm:"Mixed,comment='a ? $1 @b'"`
	F4 string    `orm:"order,size=20,index=ri3_0_idx"`
	F5 *string   `orm:"HOSP,size=20,default='it''s'"`
}

func (Rand3V1) TableName() string { return "orm_rand_3" }

type Rand3V2 struct {
	ID int64
	F0 *orm.Date      `orm:"สถานะ,index=ri3_0_idx"`
	F1 int32          `orm:"note"`
	F2 *int32         `orm:"user,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F3 float64        `orm:"Mixed,comment='a ? $1 @b'"`
	F4 string         `orm:"order,size=20,index=ri3_0_idx"`
	F5 *string        `orm:"HOSP,size=20,default='it''s'"`
	F6 *float64       `orm:"desc,default=-0.25"`
	F7 *string        `orm:"ชื่อ_ไทย,size=100"`
	F8 int16          `orm:"default_,comment=ชื่อ: ไทย"`
	F9 *orm.TimeOfDay `orm:"x"`
}

func (Rand3V2) TableName() string { return "orm_rand_3" }

type Rand3V3 struct {
	ID  int64
	F0  *orm.Date                 `orm:"สถานะ,index=ri3_0_idx"`
	F1  int32                     `orm:"note"`
	F2  *int32                    `orm:"user,oneof=1 2 -3,default=2,comment='a ? $1 @b'"`
	F3  float64                   `orm:"Mixed,comment='a ? $1 @b'"`
	F4  string                    `orm:"order,size=20,index=ri3_0_idx"`
	F5  *string                   `orm:"HOSP,size=20,default='it''s'"`
	F6  *float64                  `orm:"desc,default=-0.25"`
	F7  *string                   `orm:"ชื่อ_ไทย,size=100"`
	F8  int16                     `orm:"default_,comment=ชื่อ: ไทย"`
	F9  *orm.TimeOfDay            `orm:"x"`
	F10 *bool                     `orm:"check"`
	F11 *orm.JSON[map[string]int] `orm:"size_"`
	F12 int64                     `orm:"values,comment=50% x; -- y"`
	F13 bool                      `orm:"a1,default=true"`
}

func (Rand3V3) TableName() string { return "orm_rand_3" }

type Rand4V0 struct {
	ID int64
	F0 float64       `orm:"primary"`
	F1 string        `orm:"type_,enum='ก' 'ข ค',default='ก',index=ri4_0_idx"`
	F2 orm.TimeOfDay `orm:"key,comment=50% x; -- y,index=ri4_0_idx"`
	F3 *uint32       `orm:"ชื่อ_ไทย,index=ri4_0_idx"`
	F4 bool          `orm:"note,default=true"`
}

func (Rand4V0) TableName() string { return "orm_rand_4" }

type Rand4V1 struct {
	ID int64
	F0 float64        `orm:"primary"`
	F1 string         `orm:"type_,enum='ก' 'ข ค',default='ก',index=ri4_0_idx"`
	F2 orm.TimeOfDay  `orm:"key,comment=50% x; -- y,index=ri4_0_idx"`
	F3 *uint32        `orm:"ชื่อ_ไทย,index=ri4_0_idx"`
	F4 bool           `orm:"note,default=true"`
	F5 *time.Time     `orm:"row"`
	F6 *time.Time     `orm:"user"`
	F7 *orm.TimeOfDay `orm:"rank,index=ri4_1_idx"`
}

func (Rand4V1) TableName() string { return "orm_rand_4" }

type Rand4V2 struct {
	ID int64
	F0 float64        `orm:"primary"`
	F1 string         `orm:"type_,enum='ก' 'ข ค',default='ก',index=ri4_0_idx"`
	F2 orm.TimeOfDay  `orm:"key,comment=50% x; -- y,index=ri4_0_idx"`
	F3 *uint32        `orm:"ชื่อ_ไทย,index=ri4_0_idx"`
	F4 bool           `orm:"note,default=true"`
	F5 *time.Time     `orm:"row"`
	F6 *time.Time     `orm:"user"`
	F7 *orm.TimeOfDay `orm:"rank,index=ri4_1_idx"`
	F8 int64          `orm:"order"`
	F9 int16          `orm:"x"`
}

func (Rand4V2) TableName() string { return "orm_rand_4" }

type Rand4V3 struct {
	ID  int64
	F0  float64        `orm:"primary"`
	F1  string         `orm:"type_,enum='ก' 'ข ค',default='ก',index=ri4_0_idx"`
	F2  orm.TimeOfDay  `orm:"key,comment=50% x; -- y,index=ri4_0_idx,index=ri4_3_idx"`
	F3  *uint32        `orm:"ชื่อ_ไทย,index=ri4_0_idx"`
	F4  bool           `orm:"note,default=true"`
	F5  *time.Time     `orm:"row"`
	F6  *time.Time     `orm:"user,index=ri4_3_idx"`
	F7  *orm.TimeOfDay `orm:"rank,index=ri4_1_idx"`
	F8  int64          `orm:"order"`
	F9  int16          `orm:"x"`
	F10 bool           `orm:"HOSP,comment=ชื่อ: ไทย"`
	F11 string         `orm:"from_date,size=20"`
}

func (Rand4V3) TableName() string { return "orm_rand_4" }

type Rand5V0 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"สถานะ"`
	F1 orm.Date       `orm:"size_"`
	F2 *string        `orm:"key,size=50,default='x',index=ri5_0_idx"`
	F3 *int64         `orm:"check"`
	F4 int16          `orm:"a1,index=ri5_0_idx"`
}

func (Rand5V0) TableName() string { return "orm_rand_5" }

type Rand5V1 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"สถานะ,index=ri5_1_idx"`
	F1 orm.Date       `orm:"size_"`
	F2 *string        `orm:"key,size=50,default='x',index=ri5_0_idx"`
	F3 *int64         `orm:"check"`
	F4 int16          `orm:"a1,index=ri5_0_idx"`
	F5 *uuid.UUID     `orm:"primary"`
	F6 *bool          `orm:"from_date,default=false,index=ri5_1_idx"`
	F7 *int64         `orm:"count,comment='it''s, ok'"`
}

func (Rand5V1) TableName() string { return "orm_rand_5" }

type Rand5V2 struct {
	ID  int64
	F0  *orm.TimeOfDay            `orm:"สถานะ,index=ri5_1_idx"`
	F1  orm.Date                  `orm:"size_"`
	F2  *string                   `orm:"key,size=50,default='x',index=ri5_0_idx"`
	F3  *int64                    `orm:"check,index=ri5_2_idx:desc"`
	F4  int16                     `orm:"a1,index=ri5_0_idx,index=ri5_2_idx"`
	F5  *uuid.UUID                `orm:"primary"`
	F6  *bool                     `orm:"from_date,default=false,index=ri5_1_idx"`
	F7  *int64                    `orm:"count,comment='it''s, ok'"`
	F8  *uuid.UUID                `orm:"rank"`
	F9  *orm.TimeOfDay            `orm:"index"`
	F10 int32                     `orm:"HOSP,default=0"`
	F11 *orm.JSON[map[string]int] `orm:"x"`
}

func (Rand5V2) TableName() string { return "orm_rand_5" }

type Rand5V3 struct {
	ID  int64
	F0  *orm.TimeOfDay            `orm:"สถานะ,index=ri5_1_idx"`
	F1  orm.Date                  `orm:"size_"`
	F2  *string                   `orm:"key,size=50,default='x',index=ri5_0_idx"`
	F3  *int64                    `orm:"check,index=ri5_2_idx:desc"`
	F4  int16                     `orm:"a1,index=ri5_0_idx,index=ri5_2_idx"`
	F5  *uuid.UUID                `orm:"primary"`
	F6  *bool                     `orm:"from_date,default=false,index=ri5_1_idx"`
	F7  *int64                    `orm:"count,comment='it''s, ok'"`
	F8  *uuid.UUID                `orm:"rank"`
	F9  *orm.TimeOfDay            `orm:"index"`
	F10 int32                     `orm:"HOSP,default=0"`
	F11 *orm.JSON[map[string]int] `orm:"x"`
	F12 *uuid.UUID                `orm:"ชื่อ_ไทย"`
	F13 *orm.Date                 `orm:"select"`
}

func (Rand5V3) TableName() string { return "orm_rand_5" }

type Rand6V0 struct {
	Ka string `orm:"pk,size=10"`
	Kb int32  `orm:"pk"`
	F0 int64  `orm:"size_,index=ri6_0_idx:desc"`
	F1 *bool  `orm:"สถานะ,default=true"`
}

func (Rand6V0) TableName() string { return "orm_rand_6" }

type Rand6V1 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"size_,index=ri6_0_idx:desc"`
	F1 *bool                     `orm:"สถานะ,default=true,index=ri6_1_idx:desc"`
	F2 float64                   `orm:"rank,default=1.5,comment='a ? $1 @b'"`
	F3 uint32                    `orm:"note,comment='a ? $1 @b',index=ri6_1_idx:desc"`
	F4 *orm.JSON[map[string]int] `orm:"type_"`
	F5 *orm.TimeOfDay            `orm:"key,index=ri6_1_idx"`
}

func (Rand6V1) TableName() string { return "orm_rand_6" }

type Rand6V2 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"size_,index=ri6_0_idx:desc,index=ri6_2_idx"`
	F1 *bool                     `orm:"สถานะ,default=true,index=ri6_1_idx:desc"`
	F2 float64                   `orm:"rank,default=1.5,comment='a ? $1 @b'"`
	F3 uint32                    `orm:"note,comment='a ? $1 @b',index=ri6_1_idx:desc"`
	F4 *orm.JSON[map[string]int] `orm:"type_"`
	F5 *orm.TimeOfDay            `orm:"key,index=ri6_1_idx"`
	F6 *int16                    `orm:"a1,default=0"`
	F7 *uuid.UUID                `orm:"default_"`
}

func (Rand6V2) TableName() string { return "orm_rand_6" }

type Rand6V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 int64                     `orm:"size_,index=ri6_0_idx:desc,index=ri6_2_idx"`
	F1 *bool                     `orm:"สถานะ,default=true,index=ri6_1_idx:desc,index=ri6_3_idx"`
	F2 float64                   `orm:"rank,default=1.5,comment='a ? $1 @b'"`
	F3 uint32                    `orm:"note,comment='a ? $1 @b',index=ri6_1_idx:desc"`
	F4 *orm.JSON[map[string]int] `orm:"type_"`
	F5 *orm.TimeOfDay            `orm:"key,index=ri6_1_idx"`
	F6 *int16                    `orm:"a1,default=0"`
	F7 *uuid.UUID                `orm:"default_"`
	F8 *time.Time                `orm:"index"`
	F9 bool                      `orm:"x,index=ri6_3_idx:desc"`
}

func (Rand6V3) TableName() string { return "orm_rand_6" }

type Rand7V0 struct {
	ID uuid.UUID
	F0 *time.Time `orm:"สถานะ,index=ri7_0_idx:desc"`
	F1 *float64   `orm:"note"`
	F2 time.Time  `orm:"index,index=ri7_0_idx:desc"`
	F3 int16      `orm:"primary,index=ri7_0_idx:desc"`
	F4 time.Time  `orm:"ชื่อ_ไทย"`
}

func (Rand7V0) TableName() string { return "orm_rand_7" }

type Rand7V1 struct {
	ID uuid.UUID
	F0 *time.Time                `orm:"สถานะ,index=ri7_0_idx:desc"`
	F1 *float64                  `orm:"note"`
	F2 time.Time                 `orm:"index,index=ri7_0_idx:desc,index=ri7_1_idx:desc"`
	F3 int16                     `orm:"primary,index=ri7_0_idx:desc"`
	F4 time.Time                 `orm:"ชื่อ_ไทย"`
	F5 bool                      `orm:"rank,index=ri7_1_idx"`
	F6 *time.Time                `orm:"values"`
	F7 *orm.JSON[map[string]int] `orm:"key,comment='it''s, ok'"`
	F8 int32                     `orm:"type_,comment='it''s, ok'"`
}

func (Rand7V1) TableName() string { return "orm_rand_7" }

type Rand7V2 struct {
	ID  uuid.UUID
	F0  *time.Time                `orm:"สถานะ,index=ri7_0_idx:desc"`
	F1  *float64                  `orm:"note"`
	F2  time.Time                 `orm:"index,index=ri7_0_idx:desc,index=ri7_1_idx:desc"`
	F3  int16                     `orm:"primary,index=ri7_0_idx:desc"`
	F4  time.Time                 `orm:"ชื่อ_ไทย"`
	F5  bool                      `orm:"rank,index=ri7_1_idx"`
	F6  *time.Time                `orm:"values"`
	F7  *orm.JSON[map[string]int] `orm:"key,comment='it''s, ok'"`
	F8  int32                     `orm:"type_,comment='it''s, ok'"`
	F9  *orm.TimeOfDay            `orm:"order,index=ri7_2_idx:desc"`
	F10 *int64                    `orm:"default_"`
	F11 int64                     `orm:"x"`
}

func (Rand7V2) TableName() string { return "orm_rand_7" }

type Rand7V3 struct {
	ID  uuid.UUID
	F0  *time.Time                `orm:"สถานะ,index=ri7_0_idx:desc"`
	F1  *float64                  `orm:"note"`
	F2  time.Time                 `orm:"index,index=ri7_0_idx:desc,index=ri7_1_idx:desc"`
	F3  int16                     `orm:"primary,index=ri7_0_idx:desc"`
	F4  time.Time                 `orm:"ชื่อ_ไทย"`
	F5  bool                      `orm:"rank,index=ri7_1_idx"`
	F6  *time.Time                `orm:"values"`
	F7  *orm.JSON[map[string]int] `orm:"key,comment='it''s, ok'"`
	F8  int32                     `orm:"type_,comment='it''s, ok'"`
	F9  *orm.TimeOfDay            `orm:"order,index=ri7_2_idx:desc,index=ri7_3_idx"`
	F10 *int64                    `orm:"default_"`
	F11 int64                     `orm:"x"`
	F12 *orm.Date                 `orm:"from_date"`
}

func (Rand7V3) TableName() string { return "orm_rand_7" }

type Rand8V0 struct {
	ID int64
	F0 *float64      `orm:"primary"`
	F1 orm.TimeOfDay `orm:"row,index=ri8_0_idx"`
	F2 orm.Date      `orm:"limit,index=ri8_0_idx"`
	F3 int16         `orm:"note,default=0,index=ri8_0_idx"`
}

func (Rand8V0) TableName() string { return "orm_rand_8" }

type Rand8V1 struct {
	ID int64
	F0 *float64      `orm:"primary"`
	F1 orm.TimeOfDay `orm:"row,index=ri8_0_idx"`
	F2 orm.Date      `orm:"limit,index=ri8_0_idx"`
	F3 int16         `orm:"note,default=0,index=ri8_0_idx,index=ri8_1_idx:desc"`
	F4 *uuid.UUID    `orm:"from_date"`
	F5 *uuid.UUID    `orm:"default_,index=ri8_1_idx:desc"`
	F6 *int16        `orm:"size_"`
	F7 string        `orm:"x,size=100,default='ไทย',comment='a ? $1 @b'"`
}

func (Rand8V1) TableName() string { return "orm_rand_8" }

type Rand8V2 struct {
	ID int64
	F0 *float64      `orm:"primary"`
	F1 orm.TimeOfDay `orm:"row,index=ri8_0_idx"`
	F2 orm.Date      `orm:"limit,index=ri8_0_idx"`
	F3 int16         `orm:"note,default=0,index=ri8_0_idx,index=ri8_1_idx:desc"`
	F4 *uuid.UUID    `orm:"from_date"`
	F5 *uuid.UUID    `orm:"default_,index=ri8_1_idx:desc"`
	F6 *int16        `orm:"size_"`
	F7 string        `orm:"x,size=100,default='ไทย',comment='a ? $1 @b',index=ri8_2_idx"`
	F8 uint32        `orm:"HOSP"`
}

func (Rand8V2) TableName() string { return "orm_rand_8" }

type Rand8V3 struct {
	ID  int64
	F0  *float64                  `orm:"primary"`
	F1  orm.TimeOfDay             `orm:"row,index=ri8_0_idx"`
	F2  orm.Date                  `orm:"limit,index=ri8_0_idx"`
	F3  int16                     `orm:"note,default=0,index=ri8_0_idx,index=ri8_1_idx:desc"`
	F4  *uuid.UUID                `orm:"from_date"`
	F5  *uuid.UUID                `orm:"default_,index=ri8_1_idx:desc,index=ri8_3_idx"`
	F6  *int16                    `orm:"size_,index=ri8_3_idx:desc"`
	F7  string                    `orm:"x,size=100,default='ไทย',comment='a ? $1 @b',index=ri8_2_idx"`
	F8  uint32                    `orm:"HOSP"`
	F9  *int16                    `orm:"desc"`
	F10 float64                   `orm:"check,default=-0.25"`
	F11 *orm.JSON[map[string]int] `orm:"index"`
	F12 *orm.Date                 `orm:"name,comment=50% x; -- y"`
}

func (Rand8V3) TableName() string { return "orm_rand_8" }

type Rand9V0 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"order"`
	F1 int64          `orm:"from_date"`
	F2 *int16         `orm:"type_"`
}

func (Rand9V0) TableName() string { return "orm_rand_9" }

type Rand9V1 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"order,index=ri9_1_idx"`
	F1 int64          `orm:"from_date,index=ri9_1_idx"`
	F2 *int16         `orm:"type_,index=ri9_1_idx"`
	F3 int16          `orm:"group,comment=ชื่อ: ไทย"`
	F4 int64          `orm:"primary"`
	F5 *uuid.UUID     `orm:"index"`
}

func (Rand9V1) TableName() string { return "orm_rand_9" }

type Rand9V2 struct {
	ID int64
	F0 *orm.TimeOfDay            `orm:"order,index=ri9_1_idx"`
	F1 int64                     `orm:"from_date,index=ri9_1_idx"`
	F2 *int16                    `orm:"type_,index=ri9_1_idx"`
	F3 int16                     `orm:"group,comment=ชื่อ: ไทย"`
	F4 int64                     `orm:"primary"`
	F5 *uuid.UUID                `orm:"index"`
	F6 string                    `orm:"size_,size=20"`
	F7 *orm.JSON[map[string]int] `orm:"limit,comment='a ? $1 @b'"`
	F8 string                    `orm:"rank,enum='it''s' 'x,y',default='it''s'"`
	F9 *orm.JSON[map[string]int] `orm:"a1,comment='it''s, ok'"`
}

func (Rand9V2) TableName() string { return "orm_rand_9" }

type Rand9V3 struct {
	ID  int64
	F0  *orm.TimeOfDay            `orm:"order,index=ri9_1_idx"`
	F1  int64                     `orm:"from_date,index=ri9_1_idx"`
	F2  *int16                    `orm:"type_,index=ri9_1_idx,index=ri9_3_idx"`
	F3  int16                     `orm:"group,comment=ชื่อ: ไทย"`
	F4  int64                     `orm:"primary"`
	F5  *uuid.UUID                `orm:"index"`
	F6  string                    `orm:"size_,size=20"`
	F7  *orm.JSON[map[string]int] `orm:"limit,comment='a ? $1 @b'"`
	F8  string                    `orm:"rank,enum='it''s' 'x,y',default='it''s'"`
	F9  *orm.JSON[map[string]int] `orm:"a1,comment='it''s, ok'"`
	F10 *uuid.UUID                `orm:"values"`
	F11 *orm.JSON[map[string]int] `orm:"name"`
	F12 *uuid.UUID                `orm:"note"`
}

func (Rand9V3) TableName() string { return "orm_rand_9" }

type Rand10V0 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 uint32     `orm:"size_,comment=50% x; -- y"`
	F1 *time.Time `orm:"index,comment='a ? $1 @b',index=ri10_0_idx:desc"`
}

func (Rand10V0) TableName() string { return "orm_rand_10" }

type Rand10V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 uint32     `orm:"size_,comment=50% x; -- y"`
	F1 *time.Time `orm:"index,comment='a ? $1 @b',index=ri10_0_idx:desc"`
	F2 *uuid.UUID `orm:"count,comment='it''s, ok'"`
	F3 *int16     `orm:"name,default=-5,index=ri10_1_idx:desc"`
}

func (Rand10V1) TableName() string { return "orm_rand_10" }

type Rand10V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 uint32     `orm:"size_,comment=50% x; -- y"`
	F1 *time.Time `orm:"index,comment='a ? $1 @b',index=ri10_0_idx:desc"`
	F2 *uuid.UUID `orm:"count,comment='it''s, ok'"`
	F3 *int16     `orm:"name,default=-5,index=ri10_1_idx:desc"`
	F4 int32      `orm:"row,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri10_2_idx"`
}

func (Rand10V2) TableName() string { return "orm_rand_10" }

type Rand10V3 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 uint32         `orm:"size_,comment=50% x; -- y"`
	F1 *time.Time     `orm:"index,comment='a ? $1 @b',index=ri10_0_idx:desc"`
	F2 *uuid.UUID     `orm:"count,comment='it''s, ok'"`
	F3 *int16         `orm:"name,default=-5,index=ri10_1_idx:desc"`
	F4 int32          `orm:"row,oneof=1 2 -3,default=2,comment='it''s, ok',index=ri10_2_idx"`
	F5 *float64       `orm:"values,default=-0.25"`
	F6 int16          `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F7 *orm.TimeOfDay `orm:"สถานะ"`
	F8 *time.Time     `orm:"HOSP,comment=50% x; -- y"`
}

func (Rand10V3) TableName() string { return "orm_rand_10" }

type Rand11V0 struct {
	ID int64
	F0 float64 `orm:"HOSP,comment=ชื่อ: ไทย"`
	F1 string  `orm:"a1,size=100,index=ri11_0_idx"`
	F2 *uint32 `orm:"ชื่อ_ไทย,index=ri11_0_idx"`
	F3 *string `orm:"สถานะ,size=20,oneof='a' 'b',default='a',index=ri11_0_idx"`
}

func (Rand11V0) TableName() string { return "orm_rand_11" }

type Rand11V1 struct {
	ID int64
	F0 float64        `orm:"HOSP,comment=ชื่อ: ไทย"`
	F1 string         `orm:"a1,size=100,index=ri11_0_idx,index=ri11_1_idx:desc"`
	F2 *uint32        `orm:"ชื่อ_ไทย,index=ri11_0_idx"`
	F3 *string        `orm:"สถานะ,size=20,oneof='a' 'b',default='a',index=ri11_0_idx,index=ri11_1_idx:desc"`
	F4 *orm.TimeOfDay `orm:"user"`
	F5 *uint32        `orm:"x"`
	F6 *int16         `orm:"count"`
}

func (Rand11V1) TableName() string { return "orm_rand_11" }

type Rand11V2 struct {
	ID int64
	F0 float64        `orm:"HOSP,comment=ชื่อ: ไทย"`
	F1 string         `orm:"a1,size=100,index=ri11_0_idx,index=ri11_1_idx:desc,index=ri11_2_idx"`
	F2 *uint32        `orm:"ชื่อ_ไทย,index=ri11_0_idx,index=ri11_2_idx:desc"`
	F3 *string        `orm:"สถานะ,size=20,oneof='a' 'b',default='a',index=ri11_0_idx,index=ri11_1_idx:desc,index=ri11_2_idx"`
	F4 *orm.TimeOfDay `orm:"user"`
	F5 *uint32        `orm:"x"`
	F6 *int16         `orm:"count"`
	F7 string         `orm:"primary,size=100,default='ไทย'"`
	F8 uint32         `orm:"select"`
}

func (Rand11V2) TableName() string { return "orm_rand_11" }

type Rand11V3 struct {
	ID  int64
	F0  float64                   `orm:"HOSP,comment=ชื่อ: ไทย"`
	F1  string                    `orm:"a1,size=100,index=ri11_0_idx,index=ri11_1_idx:desc,index=ri11_2_idx"`
	F2  *uint32                   `orm:"ชื่อ_ไทย,index=ri11_0_idx,index=ri11_2_idx:desc"`
	F3  *string                   `orm:"สถานะ,size=20,oneof='a' 'b',default='a',index=ri11_0_idx,index=ri11_1_idx:desc,index=ri11_2_idx"`
	F4  *orm.TimeOfDay            `orm:"user"`
	F5  *uint32                   `orm:"x"`
	F6  *int16                    `orm:"count"`
	F7  string                    `orm:"primary,size=100,default='ไทย'"`
	F8  uint32                    `orm:"select"`
	F9  *orm.Date                 `orm:"order"`
	F10 *orm.JSON[map[string]int] `orm:"key"`
	F11 string                    `orm:"desc,size=20,default=''"`
	F12 *orm.JSON[map[string]int] `orm:"from_date"`
}

func (Rand11V3) TableName() string { return "orm_rand_11" }

type Rand12V0 struct {
	ID uuid.UUID
	F0 int32          `orm:"x"`
	F1 *orm.TimeOfDay `orm:"name,index=ri12_0_idx"`
}

func (Rand12V0) TableName() string { return "orm_rand_12" }

type Rand12V1 struct {
	ID uuid.UUID
	F0 int32          `orm:"x"`
	F1 *orm.TimeOfDay `orm:"name,index=ri12_0_idx,index=ri12_1_idx"`
	F2 *orm.TimeOfDay `orm:"primary,index=ri12_1_idx"`
}

func (Rand12V1) TableName() string { return "orm_rand_12" }

type Rand12V2 struct {
	ID uuid.UUID
	F0 int32          `orm:"x"`
	F1 *orm.TimeOfDay `orm:"name,index=ri12_0_idx,index=ri12_1_idx,index=ri12_2_idx"`
	F2 *orm.TimeOfDay `orm:"primary,index=ri12_1_idx,index=ri12_2_idx"`
	F3 *float64       `orm:"HOSP"`
}

func (Rand12V2) TableName() string { return "orm_rand_12" }

type Rand12V3 struct {
	ID uuid.UUID
	F0 int32          `orm:"x"`
	F1 *orm.TimeOfDay `orm:"name,index=ri12_0_idx,index=ri12_1_idx,index=ri12_2_idx"`
	F2 *orm.TimeOfDay `orm:"primary,index=ri12_1_idx,index=ri12_2_idx"`
	F3 *float64       `orm:"HOSP"`
	F4 *orm.TimeOfDay `orm:"a1"`
	F5 *time.Time     `orm:"values"`
}

func (Rand12V3) TableName() string { return "orm_rand_12" }

type Rand13V0 struct {
	ID int64
	F0 uint32    `orm:"x,comment=ชื่อ: ไทย"`
	F1 *string   `orm:"primary,size=100"`
	F2 uuid.UUID `orm:"HOSP,comment='a ? $1 @b',index=ri13_0_idx"`
	F3 *string   `orm:"Mixed,enum='ก' 'ข ค',default='ก',index=ri13_0_idx"`
	F4 time.Time `orm:"count,index=ri13_0_idx:desc"`
}

func (Rand13V0) TableName() string { return "orm_rand_13" }

type Rand13V1 struct {
	ID int64
	F0 uint32    `orm:"x,comment=ชื่อ: ไทย"`
	F1 *string   `orm:"primary,size=100"`
	F2 uuid.UUID `orm:"HOSP,comment='a ? $1 @b',index=ri13_0_idx,index=ri13_1_idx"`
	F3 *string   `orm:"Mixed,enum='ก' 'ข ค',default='ก',index=ri13_0_idx"`
	F4 time.Time `orm:"count,index=ri13_0_idx:desc"`
	F5 *orm.Date `orm:"from_date"`
	F6 *orm.Date `orm:"key"`
}

func (Rand13V1) TableName() string { return "orm_rand_13" }

type Rand13V2 struct {
	ID int64
	F0 uint32     `orm:"x,comment=ชื่อ: ไทย"`
	F1 *string    `orm:"primary,size=100"`
	F2 uuid.UUID  `orm:"HOSP,comment='a ? $1 @b',index=ri13_0_idx,index=ri13_1_idx"`
	F3 *string    `orm:"Mixed,enum='ก' 'ข ค',default='ก',index=ri13_0_idx"`
	F4 time.Time  `orm:"count,index=ri13_0_idx:desc"`
	F5 *orm.Date  `orm:"from_date"`
	F6 *orm.Date  `orm:"key"`
	F7 *time.Time `orm:"select,comment='it''s, ok'"`
	F8 int64      `orm:"name"`
}

func (Rand13V2) TableName() string { return "orm_rand_13" }

type Rand13V3 struct {
	ID  int64
	F0  uint32                    `orm:"x,comment=ชื่อ: ไทย"`
	F1  *string                   `orm:"primary,size=100"`
	F2  uuid.UUID                 `orm:"HOSP,comment='a ? $1 @b',index=ri13_0_idx,index=ri13_1_idx,index=ri13_3_idx"`
	F3  *string                   `orm:"Mixed,enum='ก' 'ข ค',default='ก',index=ri13_0_idx,index=ri13_3_idx"`
	F4  time.Time                 `orm:"count,index=ri13_0_idx:desc"`
	F5  *orm.Date                 `orm:"from_date"`
	F6  *orm.Date                 `orm:"key"`
	F7  *time.Time                `orm:"select,comment='it''s, ok'"`
	F8  int64                     `orm:"name,index=ri13_3_idx:desc"`
	F9  *orm.TimeOfDay            `orm:"note"`
	F10 *orm.JSON[map[string]int] `orm:"index"`
}

func (Rand13V3) TableName() string { return "orm_rand_13" }

type Rand14V0 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 time.Time  `orm:"from_date,index=ri14_0_idx"`
	F1 *float64   `orm:"limit,default=-0.25"`
	F2 []byte     `orm:"size_"`
	F3 *uuid.UUID `orm:"type_"`
	F4 time.Time  `orm:"ชื่อ_ไทย"`
}

func (Rand14V0) TableName() string { return "orm_rand_14" }

type Rand14V1 struct {
	Ka string         `orm:"pk,size=10"`
	Kb int32          `orm:"pk"`
	F0 time.Time      `orm:"from_date,index=ri14_0_idx"`
	F1 *float64       `orm:"limit,default=-0.25"`
	F2 []byte         `orm:"size_"`
	F3 *uuid.UUID     `orm:"type_,index=ri14_1_idx:desc"`
	F4 time.Time      `orm:"ชื่อ_ไทย"`
	F5 uint32         `orm:"select,comment=ชื่อ: ไทย"`
	F6 string         `orm:"default_,size=20"`
	F7 bool           `orm:"สถานะ,default=true,comment=ชื่อ: ไทย,index=ri14_1_idx"`
	F8 *orm.TimeOfDay `orm:"HOSP"`
}

func (Rand14V1) TableName() string { return "orm_rand_14" }

type Rand14V2 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  time.Time      `orm:"from_date,index=ri14_0_idx"`
	F1  *float64       `orm:"limit,default=-0.25"`
	F2  []byte         `orm:"size_"`
	F3  *uuid.UUID     `orm:"type_,index=ri14_1_idx:desc"`
	F4  time.Time      `orm:"ชื่อ_ไทย"`
	F5  uint32         `orm:"select,comment=ชื่อ: ไทย"`
	F6  string         `orm:"default_,size=20"`
	F7  bool           `orm:"สถานะ,default=true,comment=ชื่อ: ไทย,index=ri14_1_idx"`
	F8  *orm.TimeOfDay `orm:"HOSP"`
	F9  *int16         `orm:"count,comment=ชื่อ: ไทย"`
	F10 uint32         `orm:"row"`
	F11 *orm.TimeOfDay `orm:"a1,comment=ชื่อ: ไทย"`
}

func (Rand14V2) TableName() string { return "orm_rand_14" }

type Rand14V3 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  time.Time      `orm:"from_date,index=ri14_0_idx"`
	F1  *float64       `orm:"limit,default=-0.25"`
	F2  []byte         `orm:"size_"`
	F3  *uuid.UUID     `orm:"type_,index=ri14_1_idx:desc"`
	F4  time.Time      `orm:"ชื่อ_ไทย,index=ri14_3_idx"`
	F5  uint32         `orm:"select,comment=ชื่อ: ไทย"`
	F6  string         `orm:"default_,size=20"`
	F7  bool           `orm:"สถานะ,default=true,comment=ชื่อ: ไทย,index=ri14_1_idx"`
	F8  *orm.TimeOfDay `orm:"HOSP"`
	F9  *int16         `orm:"count,comment=ชื่อ: ไทย"`
	F10 uint32         `orm:"row"`
	F11 *orm.TimeOfDay `orm:"a1,comment=ชื่อ: ไทย,index=ri14_3_idx:desc"`
	F12 *orm.Date      `orm:"x"`
	F13 *orm.TimeOfDay `orm:"values"`
}

func (Rand14V3) TableName() string { return "orm_rand_14" }

type Rand15V0 struct {
	ID uuid.UUID
	F0 orm.JSON[map[string]int] `orm:"x,comment='a ? $1 @b'"`
	F1 int16                    `orm:"order,index=ri15_0_idx"`
	F2 *float64                 `orm:"Mixed,default=1.5"`
	F3 int32                    `orm:"สถานะ,comment='a ? $1 @b',index=ri15_0_idx:desc"`
}

func (Rand15V0) TableName() string { return "orm_rand_15" }

type Rand15V1 struct {
	ID uuid.UUID
	F0 orm.JSON[map[string]int]  `orm:"x,comment='a ? $1 @b'"`
	F1 int16                     `orm:"order,index=ri15_0_idx,index=ri15_1_idx:desc"`
	F2 *float64                  `orm:"Mixed,default=1.5"`
	F3 int32                     `orm:"สถานะ,comment='a ? $1 @b',index=ri15_0_idx:desc,index=ri15_1_idx"`
	F4 *orm.Date                 `orm:"row"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
}

func (Rand15V1) TableName() string { return "orm_rand_15" }

type Rand15V2 struct {
	ID uuid.UUID
	F0 orm.JSON[map[string]int]  `orm:"x,comment='a ? $1 @b'"`
	F1 int16                     `orm:"order,index=ri15_0_idx,index=ri15_1_idx:desc"`
	F2 *float64                  `orm:"Mixed,default=1.5"`
	F3 int32                     `orm:"สถานะ,comment='a ? $1 @b',index=ri15_0_idx:desc,index=ri15_1_idx"`
	F4 *orm.Date                 `orm:"row"`
	F5 *orm.JSON[map[string]int] `orm:"primary"`
	F6 int16                     `orm:"group"`
	F7 *time.Time                `orm:"count"`
	F8 *uuid.UUID                `orm:"values"`
	F9 int32                     `orm:"key,comment=50% x; -- y"`
}

func (Rand15V2) TableName() string { return "orm_rand_15" }

type Rand15V3 struct {
	ID  uuid.UUID
	F0  orm.JSON[map[string]int]  `orm:"x,comment='a ? $1 @b'"`
	F1  int16                     `orm:"order,index=ri15_0_idx,index=ri15_1_idx:desc"`
	F2  *float64                  `orm:"Mixed,default=1.5"`
	F3  int32                     `orm:"สถานะ,comment='a ? $1 @b',index=ri15_0_idx:desc,index=ri15_1_idx"`
	F4  *orm.Date                 `orm:"row"`
	F5  *orm.JSON[map[string]int] `orm:"primary"`
	F6  int16                     `orm:"group"`
	F7  *time.Time                `orm:"count"`
	F8  *uuid.UUID                `orm:"values"`
	F9  int32                     `orm:"key,comment=50% x; -- y"`
	F10 *uuid.UUID                `orm:"type_,unique=ri15_3_idx"`
	F11 bool                      `orm:"check,default=false"`
	F12 int16                     `orm:"name"`
}

func (Rand15V3) TableName() string { return "orm_rand_15" }

type Rand16V0 struct {
	ID int64
	F0 int16         `orm:"type_,index=ri16_0_idx"`
	F1 orm.Date      `orm:"note,index=ri16_0_idx"`
	F2 orm.TimeOfDay `orm:"name"`
	F3 float64       `orm:"row,default=1.5"`
}

func (Rand16V0) TableName() string { return "orm_rand_16" }

type Rand16V1 struct {
	ID int64
	F0 int16         `orm:"type_,index=ri16_0_idx,index=ri16_1_idx"`
	F1 orm.Date      `orm:"note,index=ri16_0_idx"`
	F2 orm.TimeOfDay `orm:"name,index=ri16_1_idx"`
	F3 float64       `orm:"row,default=1.5"`
	F4 int64         `orm:"key,index=ri16_1_idx"`
}

func (Rand16V1) TableName() string { return "orm_rand_16" }

type Rand16V2 struct {
	ID int64
	F0 int16         `orm:"type_,index=ri16_0_idx,index=ri16_1_idx"`
	F1 orm.Date      `orm:"note,index=ri16_0_idx"`
	F2 orm.TimeOfDay `orm:"name,index=ri16_1_idx,index=ri16_2_idx"`
	F3 float64       `orm:"row,default=1.5"`
	F4 int64         `orm:"key,index=ri16_1_idx"`
	F5 float64       `orm:"order"`
	F6 int64         `orm:"limit,index=ri16_2_idx"`
	F7 string        `orm:"size_,enum='it''s' 'x,y',default='it''s'"`
	F8 int16         `orm:"values,default=0"`
}

func (Rand16V2) TableName() string { return "orm_rand_16" }

type Rand16V3 struct {
	ID  int64
	F0  int16                     `orm:"type_,index=ri16_0_idx,index=ri16_1_idx,index=ri16_3_idx"`
	F1  orm.Date                  `orm:"note,index=ri16_0_idx"`
	F2  orm.TimeOfDay             `orm:"name,index=ri16_1_idx,index=ri16_2_idx"`
	F3  float64                   `orm:"row,default=1.5"`
	F4  int64                     `orm:"key,index=ri16_1_idx"`
	F5  float64                   `orm:"order"`
	F6  int64                     `orm:"limit,index=ri16_2_idx"`
	F7  string                    `orm:"size_,enum='it''s' 'x,y',default='it''s'"`
	F8  int16                     `orm:"values,default=0"`
	F9  int16                     `orm:"HOSP,comment='it''s, ok'"`
	F10 *orm.JSON[map[string]int] `orm:"Mixed"`
}

func (Rand16V3) TableName() string { return "orm_rand_16" }

type Rand17V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 uint32    `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F1 uuid.UUID `orm:"default_"`
	F2 []byte    `orm:"Mixed"`
	F3 []byte    `orm:"order"`
}

func (Rand17V0) TableName() string { return "orm_rand order17" }

type Rand17V1 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 uint32    `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F1 uuid.UUID `orm:"default_"`
	F2 []byte    `orm:"Mixed"`
	F3 []byte    `orm:"order"`
	F4 *bool     `orm:"size_,default=false"`
	F5 bool      `orm:"group,comment='a ? $1 @b'"`
	F6 int32     `orm:"type_"`
}

func (Rand17V1) TableName() string { return "orm_rand order17" }

type Rand17V2 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 uint32    `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F1 uuid.UUID `orm:"default_,index=ri17_2_idx"`
	F2 []byte    `orm:"Mixed"`
	F3 []byte    `orm:"order"`
	F4 *bool     `orm:"size_,default=false"`
	F5 bool      `orm:"group,comment='a ? $1 @b'"`
	F6 int32     `orm:"type_"`
	F7 uint32    `orm:"user"`
	F8 float64   `orm:"limit"`
	F9 *int64    `orm:"name"`
}

func (Rand17V2) TableName() string { return "orm_rand order17" }

type Rand17V3 struct {
	Ka  string         `orm:"pk,size=10"`
	Kb  int32          `orm:"pk"`
	F0  uint32         `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F1  uuid.UUID      `orm:"default_,index=ri17_2_idx"`
	F2  []byte         `orm:"Mixed"`
	F3  []byte         `orm:"order"`
	F4  *bool          `orm:"size_,default=false"`
	F5  bool           `orm:"group,comment='a ? $1 @b',index=ri17_3_idx"`
	F6  int32          `orm:"type_"`
	F7  uint32         `orm:"user"`
	F8  float64        `orm:"limit"`
	F9  *int64         `orm:"name,index=ri17_3_idx"`
	F10 *int32         `orm:"index,default=0"`
	F11 *time.Time     `orm:"desc"`
	F12 *orm.TimeOfDay `orm:"from_date"`
}

func (Rand17V3) TableName() string { return "orm_rand order17" }

type Rand18V0 struct {
	Ka string  `orm:"pk,size=10"`
	Kb int32   `orm:"pk"`
	F0 float64 `orm:"limit"`
	F1 *int64  `orm:"desc"`
}

func (Rand18V0) TableName() string { return "orm_rand_18" }

type Rand18V1 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 float64    `orm:"limit"`
	F1 *int64     `orm:"desc,index=ri18_1_idx"`
	F2 *time.Time `orm:"primary,comment='a ? $1 @b',index=ri18_1_idx"`
	F3 *int16     `orm:"สถานะ,index=ri18_1_idx:desc"`
}

func (Rand18V1) TableName() string { return "orm_rand_18" }

type Rand18V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 float64    `orm:"limit"`
	F1 *int64     `orm:"desc,index=ri18_1_idx,index=ri18_2_idx:desc"`
	F2 *time.Time `orm:"primary,comment='a ? $1 @b',index=ri18_1_idx"`
	F3 *int16     `orm:"สถานะ,index=ri18_1_idx:desc,index=ri18_2_idx"`
	F4 *uint32    `orm:"from_date"`
	F5 string     `orm:"a1,size=100,comment='it''s, ok'"`
}

func (Rand18V2) TableName() string { return "orm_rand_18" }

type Rand18V3 struct {
	Ka string                    `orm:"pk,size=10"`
	Kb int32                     `orm:"pk"`
	F0 float64                   `orm:"limit"`
	F1 *int64                    `orm:"desc,index=ri18_1_idx,index=ri18_2_idx:desc"`
	F2 *time.Time                `orm:"primary,comment='a ? $1 @b',index=ri18_1_idx"`
	F3 *int16                    `orm:"สถานะ,index=ri18_1_idx:desc,index=ri18_2_idx"`
	F4 *uint32                   `orm:"from_date"`
	F5 string                    `orm:"a1,size=100,comment='it''s, ok'"`
	F6 *orm.JSON[map[string]int] `orm:"note"`
	F7 *time.Time                `orm:"user,comment=ชื่อ: ไทย"`
	F8 *string                   `orm:"order,size=50,comment='a ? $1 @b'"`
	F9 *uuid.UUID                `orm:"group"`
}

func (Rand18V3) TableName() string { return "orm_rand_18" }

type Rand19V0 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 string   `orm:"key,size=20,comment='a ? $1 @b'"`
	F1 *bool    `orm:"size_"`
	F2 *float64 `orm:"select,default=-0.25"`
	F3 *uint32  `orm:"order"`
}

func (Rand19V0) TableName() string { return "orm_rand_ตาราง19" }

type Rand19V1 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 string   `orm:"key,size=20,comment='a ? $1 @b'"`
	F1 *bool    `orm:"size_"`
	F2 *float64 `orm:"select,default=-0.25"`
	F3 *uint32  `orm:"order"`
	F4 *uint32  `orm:"from_date,index=ri19_1_idx"`
	F5 int64    `orm:"ชื่อ_ไทย,index=ri19_1_idx"`
	F6 string   `orm:"a1,size=20,index=ri19_1_idx"`
}

func (Rand19V1) TableName() string { return "orm_rand_ตาราง19" }

type Rand19V2 struct {
	Ka string   `orm:"pk,size=10"`
	Kb int32    `orm:"pk"`
	F0 string   `orm:"key,size=20,comment='a ? $1 @b'"`
	F1 *bool    `orm:"size_"`
	F2 *float64 `orm:"select,default=-0.25"`
	F3 *uint32  `orm:"order"`
	F4 *uint32  `orm:"from_date,index=ri19_1_idx"`
	F5 int64    `orm:"ชื่อ_ไทย,index=ri19_1_idx"`
	F6 string   `orm:"a1,size=20,index=ri19_1_idx"`
	F7 *float64 `orm:"note,default=-0.25"`
}

func (Rand19V2) TableName() string { return "orm_rand_ตาราง19" }

type Rand19V3 struct {
	Ka  string   `orm:"pk,size=10"`
	Kb  int32    `orm:"pk"`
	F0  string   `orm:"key,size=20,comment='a ? $1 @b',index=ri19_3_idx:desc"`
	F1  *bool    `orm:"size_"`
	F2  *float64 `orm:"select,default=-0.25"`
	F3  *uint32  `orm:"order,index=ri19_3_idx"`
	F4  *uint32  `orm:"from_date,index=ri19_1_idx"`
	F5  int64    `orm:"ชื่อ_ไทย,index=ri19_1_idx"`
	F6  string   `orm:"a1,size=20,index=ri19_1_idx"`
	F7  *float64 `orm:"note,default=-0.25"`
	F8  int64    `orm:"row,comment='a ? $1 @b'"`
	F9  float64  `orm:"count"`
	F10 *int64   `orm:"user"`
}

func (Rand19V3) TableName() string { return "orm_rand_ตาราง19" }

type Rand20V0 struct {
	ID uuid.UUID
	F0 orm.Date  `orm:"HOSP"`
	F1 int32     `orm:"count,default=0,index=ri20_0_idx:desc"`
	F2 uuid.UUID `orm:"primary,index=ri20_0_idx"`
	F3 *string   `orm:"from_date,size=100,comment='it''s, ok',index=ri20_0_idx"`
}

func (Rand20V0) TableName() string { return "orm_rand_Mixed20" }

type Rand20V1 struct {
	ID uuid.UUID
	F0 orm.Date   `orm:"HOSP"`
	F1 int32      `orm:"count,default=0,index=ri20_0_idx:desc,index=ri20_1_idx"`
	F2 uuid.UUID  `orm:"primary,index=ri20_0_idx"`
	F3 *string    `orm:"from_date,size=100,comment='it''s, ok',index=ri20_0_idx"`
	F4 *uuid.UUID `orm:"ชื่อ_ไทย"`
	F5 int16      `orm:"order,index=ri20_1_idx"`
	F6 int64      `orm:"select,index=ri20_1_idx:desc"`
	F7 *orm.Date  `orm:"x"`
}

func (Rand20V1) TableName() string { return "orm_rand_Mixed20" }

type Rand20V2 struct {
	ID uuid.UUID
	F0 orm.Date   `orm:"HOSP"`
	F1 int32      `orm:"count,default=0,index=ri20_0_idx:desc,index=ri20_1_idx,index=ri20_2_idx:desc"`
	F2 uuid.UUID  `orm:"primary,index=ri20_0_idx"`
	F3 *string    `orm:"from_date,size=100,comment='it''s, ok',index=ri20_0_idx"`
	F4 *uuid.UUID `orm:"ชื่อ_ไทย"`
	F5 int16      `orm:"order,index=ri20_1_idx"`
	F6 int64      `orm:"select,index=ri20_1_idx:desc"`
	F7 *orm.Date  `orm:"x"`
	F8 *string    `orm:"key,size=100,default='a b'"`
	F9 *time.Time `orm:"default_"`
}

func (Rand20V2) TableName() string { return "orm_rand_Mixed20" }

type Rand20V3 struct {
	ID  uuid.UUID
	F0  orm.Date   `orm:"HOSP"`
	F1  int32      `orm:"count,default=0,index=ri20_0_idx:desc,index=ri20_1_idx,index=ri20_2_idx:desc"`
	F2  uuid.UUID  `orm:"primary,index=ri20_0_idx"`
	F3  *string    `orm:"from_date,size=100,comment='it''s, ok',index=ri20_0_idx,index=ri20_3_idx"`
	F4  *uuid.UUID `orm:"ชื่อ_ไทย"`
	F5  int16      `orm:"order,index=ri20_1_idx"`
	F6  int64      `orm:"select,index=ri20_1_idx:desc"`
	F7  *orm.Date  `orm:"x"`
	F8  *string    `orm:"key,size=100,default='a b'"`
	F9  *time.Time `orm:"default_"`
	F10 *string    `orm:"a1,size=20,oneof='it''s' 'x,y',default='it''s'"`
	F11 *bool      `orm:"name"`
}

func (Rand20V3) TableName() string { return "orm_rand_Mixed20" }

type Rand21V0 struct {
	ID uuid.UUID
	F0 *uuid.UUID `orm:"type_,index=ri21_0_idx:desc"`
	F1 string     `orm:"size_,enum='a' 'b',default='a',index=ri21_0_idx"`
}

func (Rand21V0) TableName() string { return "orm_rand_21" }

type Rand21V1 struct {
	ID uuid.UUID
	F0 *uuid.UUID `orm:"type_,index=ri21_0_idx:desc,index=ri21_1_idx"`
	F1 string     `orm:"size_,enum='a' 'b',default='a',index=ri21_0_idx,index=ri21_1_idx"`
	F2 float64    `orm:"user,default=1.5"`
	F3 *time.Time `orm:"ชื่อ_ไทย,index=ri21_1_idx:desc"`
}

func (Rand21V1) TableName() string { return "orm_rand_21" }

type Rand21V2 struct {
	ID uuid.UUID
	F0 *uuid.UUID `orm:"type_,index=ri21_0_idx:desc,index=ri21_1_idx"`
	F1 string     `orm:"size_,enum='a' 'b',default='a',index=ri21_0_idx,index=ri21_1_idx"`
	F2 float64    `orm:"user,default=1.5"`
	F3 *time.Time `orm:"ชื่อ_ไทย,index=ri21_1_idx:desc"`
	F4 *uuid.UUID `orm:"Mixed"`
}

func (Rand21V2) TableName() string { return "orm_rand_21" }

type Rand21V3 struct {
	ID uuid.UUID
	F0 *uuid.UUID                `orm:"type_,index=ri21_0_idx:desc,index=ri21_1_idx"`
	F1 string                    `orm:"size_,enum='a' 'b',default='a',index=ri21_0_idx,index=ri21_1_idx"`
	F2 float64                   `orm:"user,default=1.5"`
	F3 *time.Time                `orm:"ชื่อ_ไทย,index=ri21_1_idx:desc"`
	F4 *uuid.UUID                `orm:"Mixed"`
	F5 *uuid.UUID                `orm:"rank,index=ri21_3_idx:desc"`
	F6 *orm.TimeOfDay            `orm:"index"`
	F7 *orm.JSON[map[string]int] `orm:"check"`
	F8 *uuid.UUID                `orm:"count"`
}

func (Rand21V3) TableName() string { return "orm_rand_21" }

type Rand22V0 struct {
	ID int64
	F0 *time.Time `orm:"HOSP"`
	F1 float64    `orm:"count,comment='it''s, ok'"`
	F2 int64      `orm:"check"`
	F3 uuid.UUID  `orm:"type_"`
}

func (Rand22V0) TableName() string { return "orm_rand_22" }

type Rand22V1 struct {
	ID int64
	F0 *time.Time `orm:"HOSP"`
	F1 float64    `orm:"count,comment='it''s, ok'"`
	F2 int64      `orm:"check"`
	F3 uuid.UUID  `orm:"type_,index=ri22_1_idx:desc"`
	F4 uint32     `orm:"user,index=ri22_1_idx:desc"`
	F5 bool       `orm:"Mixed,comment=50% x; -- y"`
	F6 uint32     `orm:"select"`
	F7 int64      `orm:"x"`
}

func (Rand22V1) TableName() string { return "orm_rand_22" }

type Rand22V2 struct {
	ID int64
	F0 *time.Time     `orm:"HOSP"`
	F1 float64        `orm:"count,comment='it''s, ok'"`
	F2 int64          `orm:"check"`
	F3 uuid.UUID      `orm:"type_,index=ri22_1_idx:desc,index=ri22_2_idx"`
	F4 uint32         `orm:"user,index=ri22_1_idx:desc"`
	F5 bool           `orm:"Mixed,comment=50% x; -- y"`
	F6 uint32         `orm:"select"`
	F7 int64          `orm:"x"`
	F8 string         `orm:"limit,size=50"`
	F9 *orm.TimeOfDay `orm:"row,index=ri22_2_idx"`
}

func (Rand22V2) TableName() string { return "orm_rand_22" }

type Rand22V3 struct {
	ID  int64
	F0  *time.Time                `orm:"HOSP"`
	F1  float64                   `orm:"count,comment='it''s, ok'"`
	F2  int64                     `orm:"check"`
	F3  uuid.UUID                 `orm:"type_,index=ri22_1_idx:desc,index=ri22_2_idx"`
	F4  uint32                    `orm:"user,index=ri22_1_idx:desc"`
	F5  bool                      `orm:"Mixed,comment=50% x; -- y"`
	F6  uint32                    `orm:"select"`
	F7  int64                     `orm:"x"`
	F8  string                    `orm:"limit,size=50"`
	F9  *orm.TimeOfDay            `orm:"row,index=ri22_2_idx"`
	F10 *orm.JSON[map[string]int] `orm:"desc"`
	F11 *uint32                   `orm:"name"`
	F12 int16                     `orm:"values,comment='it''s, ok',index=ri22_3_idx"`
	F13 *time.Time                `orm:"group"`
}

func (Rand22V3) TableName() string { return "orm_rand_22" }

type Rand23V0 struct {
	ID int64
	F0 int16    `orm:"Mixed,comment=50% x; -- y"`
	F1 *float64 `orm:"type_"`
}

func (Rand23V0) TableName() string { return "orm_rand_23" }

type Rand23V1 struct {
	ID int64
	F0 int16          `orm:"Mixed,comment=50% x; -- y"`
	F1 *float64       `orm:"type_"`
	F2 *orm.TimeOfDay `orm:"HOSP,unique=ri23_1_idx"`
	F3 bool           `orm:"a1"`
	F4 int32          `orm:"size_"`
	F5 uint32         `orm:"สถานะ"`
}

func (Rand23V1) TableName() string { return "orm_rand_23" }

type Rand23V2 struct {
	ID int64
	F0 int16          `orm:"Mixed,comment=50% x; -- y,index=ri23_2_idx:desc"`
	F1 *float64       `orm:"type_"`
	F2 *orm.TimeOfDay `orm:"HOSP,unique=ri23_1_idx"`
	F3 bool           `orm:"a1"`
	F4 int32          `orm:"size_,index=ri23_2_idx:desc"`
	F5 uint32         `orm:"สถานะ"`
	F6 *orm.TimeOfDay `orm:"ชื่อ_ไทย,comment='it''s, ok'"`
	F7 int64          `orm:"name"`
	F8 *uuid.UUID     `orm:"select,index=ri23_2_idx:desc"`
}

func (Rand23V2) TableName() string { return "orm_rand_23" }

type Rand23V3 struct {
	ID  int64
	F0  int16          `orm:"Mixed,comment=50% x; -- y,index=ri23_2_idx:desc"`
	F1  *float64       `orm:"type_"`
	F2  *orm.TimeOfDay `orm:"HOSP,unique=ri23_1_idx"`
	F3  bool           `orm:"a1"`
	F4  int32          `orm:"size_,index=ri23_2_idx:desc"`
	F5  uint32         `orm:"สถานะ,index=ri23_3_idx"`
	F6  *orm.TimeOfDay `orm:"ชื่อ_ไทย,comment='it''s, ok'"`
	F7  int64          `orm:"name"`
	F8  *uuid.UUID     `orm:"select,index=ri23_2_idx:desc"`
	F9  string         `orm:"note,size=20"`
	F10 *bool          `orm:"check,default=true"`
}

func (Rand23V3) TableName() string { return "orm_rand_23" }

type Rand24V0 struct {
	ID int64
	F0 *int32  `orm:"values,default=0,comment=50% x; -- y"`
	F1 *string `orm:"key,size=100,index=ri24_0_idx"`
	F2 int64   `orm:"default_,index=ri24_0_idx"`
}

func (Rand24V0) TableName() string { return "orm_rand_24" }

type Rand24V1 struct {
	ID int64
	F0 *int32  `orm:"values,default=0,comment=50% x; -- y,index=ri24_1_idx"`
	F1 *string `orm:"key,size=100,index=ri24_0_idx,index=ri24_1_idx"`
	F2 int64   `orm:"default_,index=ri24_0_idx,index=ri24_1_idx"`
	F3 string  `orm:"rank,size=100,default='ไทย'"`
	F4 *int16  `orm:"primary,oneof=1 2 -3,default=2"`
}

func (Rand24V1) TableName() string { return "orm_rand_24" }

type Rand24V2 struct {
	ID int64
	F0 *int32   `orm:"values,default=0,comment=50% x; -- y,index=ri24_1_idx"`
	F1 *string  `orm:"key,size=100,index=ri24_0_idx,index=ri24_1_idx,index=ri24_2_idx"`
	F2 int64    `orm:"default_,index=ri24_0_idx,index=ri24_1_idx,index=ri24_2_idx:desc"`
	F3 string   `orm:"rank,size=100,default='ไทย'"`
	F4 *int16   `orm:"primary,oneof=1 2 -3,default=2"`
	F5 *float64 `orm:"user"`
	F6 int32    `orm:"from_date"`
	F7 *int64   `orm:"group,comment='it''s, ok',index=ri24_2_idx"`
}

func (Rand24V2) TableName() string { return "orm_rand_24" }

type Rand24V3 struct {
	ID  int64
	F0  *int32     `orm:"values,default=0,comment=50% x; -- y,index=ri24_1_idx,index=ri24_3_idx:desc"`
	F1  *string    `orm:"key,size=100,index=ri24_0_idx,index=ri24_1_idx,index=ri24_2_idx"`
	F2  int64      `orm:"default_,index=ri24_0_idx,index=ri24_1_idx,index=ri24_2_idx:desc"`
	F3  string     `orm:"rank,size=100,default='ไทย'"`
	F4  *int16     `orm:"primary,oneof=1 2 -3,default=2"`
	F5  *float64   `orm:"user"`
	F6  int32      `orm:"from_date"`
	F7  *int64     `orm:"group,comment='it''s, ok',index=ri24_2_idx"`
	F8  uint32     `orm:"a1,index=ri24_3_idx:desc"`
	F9  int64      `orm:"HOSP,comment='it''s, ok'"`
	F10 *uuid.UUID `orm:"order"`
	F11 *orm.Date  `orm:"check,index=ri24_3_idx"`
}

func (Rand24V3) TableName() string { return "orm_rand_24" }

type Rand25V0 struct {
	ID uuid.UUID
	F0 *int32  `orm:"select"`
	F1 *uint32 `orm:"a1,comment='a ? $1 @b',index=ri25_0_idx"`
}

func (Rand25V0) TableName() string { return "orm_rand_Mixed25" }

type Rand25V1 struct {
	ID uuid.UUID
	F0 *int32                    `orm:"select,index=ri25_1_idx:desc"`
	F1 *uint32                   `orm:"a1,comment='a ? $1 @b',index=ri25_0_idx"`
	F2 *orm.JSON[map[string]int] `orm:"index"`
	F3 *uuid.UUID                `orm:"note"`
	F4 *time.Time                `orm:"from_date,comment='it''s, ok'"`
}

func (Rand25V1) TableName() string { return "orm_rand_Mixed25" }

type Rand25V2 struct {
	ID uuid.UUID
	F0 *int32                    `orm:"select,index=ri25_1_idx:desc"`
	F1 *uint32                   `orm:"a1,comment='a ? $1 @b',index=ri25_0_idx"`
	F2 *orm.JSON[map[string]int] `orm:"index"`
	F3 *uuid.UUID                `orm:"note,index=ri25_2_idx"`
	F4 *time.Time                `orm:"from_date,comment='it''s, ok'"`
	F5 string                    `orm:"check,size=20"`
	F6 *orm.TimeOfDay            `orm:"size_"`
	F7 int64                     `orm:"user"`
	F8 *int64                    `orm:"default_,comment=ชื่อ: ไทย"`
}

func (Rand25V2) TableName() string { return "orm_rand_Mixed25" }

type Rand25V3 struct {
	ID uuid.UUID
	F0 *int32                    `orm:"select,index=ri25_1_idx:desc"`
	F1 *uint32                   `orm:"a1,comment='a ? $1 @b',index=ri25_0_idx"`
	F2 *orm.JSON[map[string]int] `orm:"index"`
	F3 *uuid.UUID                `orm:"note,index=ri25_2_idx"`
	F4 *time.Time                `orm:"from_date,comment='it''s, ok'"`
	F5 string                    `orm:"check,size=20"`
	F6 *orm.TimeOfDay            `orm:"size_"`
	F7 int64                     `orm:"user"`
	F8 *int64                    `orm:"default_,comment=ชื่อ: ไทย"`
	F9 bool                      `orm:"name"`
}

func (Rand25V3) TableName() string { return "orm_rand_Mixed25" }

type Rand26V0 struct {
	ID int64
	F0 int32                    `orm:"note,index=ri26_0_idx"`
	F1 *uuid.UUID               `orm:"group"`
	F2 *uint32                  `orm:"a1,index=ri26_0_idx"`
	F3 orm.JSON[map[string]int] `orm:"สถานะ"`
	F4 orm.Date                 `orm:"default_,index=ri26_0_idx"`
}

func (Rand26V0) TableName() string { return "orm_rand_26" }

type Rand26V1 struct {
	ID int64
	F0 int32                    `orm:"note,index=ri26_0_idx,index=ri26_1_idx"`
	F1 *uuid.UUID               `orm:"group"`
	F2 *uint32                  `orm:"a1,index=ri26_0_idx"`
	F3 orm.JSON[map[string]int] `orm:"สถานะ"`
	F4 orm.Date                 `orm:"default_,index=ri26_0_idx,index=ri26_1_idx"`
	F5 *string                  `orm:"name,enum='a' 'b',default='a'"`
	F6 *float64                 `orm:"values"`
	F7 *int64                   `orm:"select"`
}

func (Rand26V1) TableName() string { return "orm_rand_26" }

type Rand26V2 struct {
	ID  int64
	F0  int32                    `orm:"note,index=ri26_0_idx,index=ri26_1_idx"`
	F1  *uuid.UUID               `orm:"group"`
	F2  *uint32                  `orm:"a1,index=ri26_0_idx,index=ri26_2_idx"`
	F3  orm.JSON[map[string]int] `orm:"สถานะ"`
	F4  orm.Date                 `orm:"default_,index=ri26_0_idx,index=ri26_1_idx"`
	F5  *string                  `orm:"name,enum='a' 'b',default='a',index=ri26_2_idx"`
	F6  *float64                 `orm:"values"`
	F7  *int64                   `orm:"select"`
	F8  *time.Time               `orm:"type_,comment=ชื่อ: ไทย"`
	F9  float64                  `orm:"desc"`
	F10 bool                     `orm:"check,comment=ชื่อ: ไทย"`
	F11 *orm.Date                `orm:"index"`
}

func (Rand26V2) TableName() string { return "orm_rand_26" }

type Rand26V3 struct {
	ID  int64
	F0  int32                    `orm:"note,index=ri26_0_idx,index=ri26_1_idx"`
	F1  *uuid.UUID               `orm:"group,index=ri26_3_idx"`
	F2  *uint32                  `orm:"a1,index=ri26_0_idx,index=ri26_2_idx"`
	F3  orm.JSON[map[string]int] `orm:"สถานะ"`
	F4  orm.Date                 `orm:"default_,index=ri26_0_idx,index=ri26_1_idx"`
	F5  *string                  `orm:"name,enum='a' 'b',default='a',index=ri26_2_idx,index=ri26_3_idx"`
	F6  *float64                 `orm:"values"`
	F7  *int64                   `orm:"select"`
	F8  *time.Time               `orm:"type_,comment=ชื่อ: ไทย"`
	F9  float64                  `orm:"desc"`
	F10 bool                     `orm:"check,comment=ชื่อ: ไทย"`
	F11 *orm.Date                `orm:"index"`
	F12 *uuid.UUID               `orm:"count,comment=ชื่อ: ไทย,index=ri26_3_idx"`
	F13 float64                  `orm:"row,default=-0.25"`
}

func (Rand26V3) TableName() string { return "orm_rand_26" }

type Rand27V0 struct {
	ID int64
	F0 *string   `orm:"name,size=50,default='x',index=ri27_0_idx"`
	F1 uuid.UUID `orm:"check,index=ri27_0_idx"`
}

func (Rand27V0) TableName() string { return "orm_rand_ตาราง27" }

type Rand27V1 struct {
	ID int64
	F0 *string   `orm:"name,size=50,default='x',index=ri27_0_idx,index=ri27_1_idx"`
	F1 uuid.UUID `orm:"check,index=ri27_0_idx,index=ri27_1_idx:desc"`
	F2 uint32    `orm:"a1,index=ri27_1_idx"`
}

func (Rand27V1) TableName() string { return "orm_rand_ตาราง27" }

type Rand27V2 struct {
	ID int64
	F0 *string    `orm:"name,size=50,default='x',index=ri27_0_idx,index=ri27_1_idx,index=ri27_2_idx"`
	F1 uuid.UUID  `orm:"check,index=ri27_0_idx,index=ri27_1_idx:desc,index=ri27_2_idx"`
	F2 uint32     `orm:"a1,index=ri27_1_idx"`
	F3 *uuid.UUID `orm:"order,comment=50% x; -- y,index=ri27_2_idx"`
}

func (Rand27V2) TableName() string { return "orm_rand_ตาราง27" }

type Rand27V3 struct {
	ID int64
	F0 *string    `orm:"name,size=50,default='x',index=ri27_0_idx,index=ri27_1_idx,index=ri27_2_idx,index=ri27_3_idx"`
	F1 uuid.UUID  `orm:"check,index=ri27_0_idx,index=ri27_1_idx:desc,index=ri27_2_idx"`
	F2 uint32     `orm:"a1,index=ri27_1_idx,index=ri27_3_idx"`
	F3 *uuid.UUID `orm:"order,comment=50% x; -- y,index=ri27_2_idx,index=ri27_3_idx"`
	F4 bool       `orm:"user"`
	F5 float64    `orm:"values"`
}

func (Rand27V3) TableName() string { return "orm_rand_ตาราง27" }

type Rand28V0 struct {
	ID int64
	F0 []byte  `orm:"x"`
	F1 float64 `orm:"a1,default=1.5,comment=ชื่อ: ไทย"`
	F2 *string `orm:"ชื่อ_ไทย,size=20,index=ri28_0_idx:desc"`
	F3 *int64  `orm:"row,index=ri28_0_idx"`
}

func (Rand28V0) TableName() string { return "orm_rand_28" }

type Rand28V1 struct {
	ID int64
	F0 []byte     `orm:"x"`
	F1 float64    `orm:"a1,default=1.5,comment=ชื่อ: ไทย"`
	F2 *string    `orm:"ชื่อ_ไทย,size=20,index=ri28_0_idx:desc"`
	F3 *int64     `orm:"row,index=ri28_0_idx"`
	F4 *uuid.UUID `orm:"values"`
	F5 *float64   `orm:"limit,default=-0.25"`
	F6 *int64     `orm:"group,index=ri28_1_idx:desc"`
}

func (Rand28V1) TableName() string { return "orm_rand_28" }

type Rand28V2 struct {
	ID int64
	F0 []byte     `orm:"x"`
	F1 float64    `orm:"a1,default=1.5,comment=ชื่อ: ไทย"`
	F2 *string    `orm:"ชื่อ_ไทย,size=20,index=ri28_0_idx:desc,index=ri28_2_idx:desc"`
	F3 *int64     `orm:"row,index=ri28_0_idx,index=ri28_2_idx"`
	F4 *uuid.UUID `orm:"values"`
	F5 *float64   `orm:"limit,default=-0.25"`
	F6 *int64     `orm:"group,index=ri28_1_idx:desc"`
	F7 *orm.Date  `orm:"default_,comment=50% x; -- y"`
	F8 *float64   `orm:"name,default=-0.25"`
}

func (Rand28V2) TableName() string { return "orm_rand_28" }

type Rand28V3 struct {
	ID  int64
	F0  []byte     `orm:"x"`
	F1  float64    `orm:"a1,default=1.5,comment=ชื่อ: ไทย"`
	F2  *string    `orm:"ชื่อ_ไทย,size=20,index=ri28_0_idx:desc,index=ri28_2_idx:desc"`
	F3  *int64     `orm:"row,index=ri28_0_idx,index=ri28_2_idx,index=ri28_3_idx"`
	F4  *uuid.UUID `orm:"values"`
	F5  *float64   `orm:"limit,default=-0.25"`
	F6  *int64     `orm:"group,index=ri28_1_idx:desc"`
	F7  *orm.Date  `orm:"default_,comment=50% x; -- y"`
	F8  *float64   `orm:"name,default=-0.25"`
	F9  *int16     `orm:"user,comment=50% x; -- y"`
	F10 *orm.Date  `orm:"Mixed,comment='a ? $1 @b',index=ri28_3_idx:desc"`
}

func (Rand28V3) TableName() string { return "orm_rand_28" }

type Rand29V0 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 time.Time `orm:"order,comment='it''s, ok',index=ri29_0_idx"`
	F1 []byte    `orm:"desc"`
}

func (Rand29V0) TableName() string { return "orm_rand_29" }

type Rand29V1 struct {
	Ka string    `orm:"pk,size=10"`
	Kb int32     `orm:"pk"`
	F0 time.Time `orm:"order,comment='it''s, ok',index=ri29_0_idx,index=ri29_1_idx:desc"`
	F1 []byte    `orm:"desc"`
	F2 *bool     `orm:"name,index=ri29_1_idx"`
	F3 float64   `orm:"size_,default=1.5"`
	F4 float64   `orm:"x,default=-0.25,comment='it''s, ok'"`
}

func (Rand29V1) TableName() string { return "orm_rand_29" }

type Rand29V2 struct {
	Ka string     `orm:"pk,size=10"`
	Kb int32      `orm:"pk"`
	F0 time.Time  `orm:"order,comment='it''s, ok',index=ri29_0_idx,index=ri29_1_idx:desc,index=ri29_2_idx:desc"`
	F1 []byte     `orm:"desc"`
	F2 *bool      `orm:"name,index=ri29_1_idx"`
	F3 float64    `orm:"size_,default=1.5"`
	F4 float64    `orm:"x,default=-0.25,comment='it''s, ok'"`
	F5 *orm.Date  `orm:"type_,index=ri29_2_idx:desc"`
	F6 int32      `orm:"user"`
	F7 *time.Time `orm:"rank"`
}

func (Rand29V2) TableName() string { return "orm_rand_29" }

type Rand29V3 struct {
	Ka  string                    `orm:"pk,size=10"`
	Kb  int32                     `orm:"pk"`
	F0  time.Time                 `orm:"order,comment='it''s, ok',index=ri29_0_idx,index=ri29_1_idx:desc,index=ri29_2_idx:desc"`
	F1  []byte                    `orm:"desc"`
	F2  *bool                     `orm:"name,index=ri29_1_idx"`
	F3  float64                   `orm:"size_,default=1.5"`
	F4  float64                   `orm:"x,default=-0.25,comment='it''s, ok'"`
	F5  *orm.Date                 `orm:"type_,index=ri29_2_idx:desc"`
	F6  int32                     `orm:"user"`
	F7  *time.Time                `orm:"rank"`
	F8  *time.Time                `orm:"from_date"`
	F9  *orm.JSON[map[string]int] `orm:"ชื่อ_ไทย"`
	F10 int32                     `orm:"limit,comment=ชื่อ: ไทย,index=ri29_3_idx:desc"`
	F11 bool                      `orm:"row,comment='a ? $1 @b'"`
}

func (Rand29V3) TableName() string { return "orm_rand_29" }

type Rand30V0 struct {
	ID int64
	F0 *uuid.UUID `orm:"group"`
	F1 int32      `orm:"a1,default=7,index=ri30_0_idx"`
	F2 *int64     `orm:"select,index=ri30_0_idx"`
	F3 time.Time  `orm:"rank,index=ri30_0_idx"`
}

func (Rand30V0) TableName() string { return "orm_rand_Mixed30" }

type Rand30V1 struct {
	ID int64
	F0 *uuid.UUID     `orm:"group"`
	F1 int32          `orm:"a1,default=7,index=ri30_0_idx"`
	F2 *int64         `orm:"select,index=ri30_0_idx"`
	F3 time.Time      `orm:"rank,index=ri30_0_idx"`
	F4 *orm.TimeOfDay `orm:"row"`
	F5 uint32         `orm:"check"`
}

func (Rand30V1) TableName() string { return "orm_rand_Mixed30" }

type Rand30V2 struct {
	ID int64
	F0 *uuid.UUID     `orm:"group"`
	F1 int32          `orm:"a1,default=7,index=ri30_0_idx"`
	F2 *int64         `orm:"select,index=ri30_0_idx,index=ri30_2_idx"`
	F3 time.Time      `orm:"rank,index=ri30_0_idx,index=ri30_2_idx"`
	F4 *orm.TimeOfDay `orm:"row"`
	F5 uint32         `orm:"check,index=ri30_2_idx"`
	F6 *orm.Date      `orm:"limit"`
}

func (Rand30V2) TableName() string { return "orm_rand_Mixed30" }

type Rand30V3 struct {
	ID int64
	F0 *uuid.UUID     `orm:"group"`
	F1 int32          `orm:"a1,default=7,index=ri30_0_idx"`
	F2 *int64         `orm:"select,index=ri30_0_idx,index=ri30_2_idx,index=ri30_3_idx:desc"`
	F3 time.Time      `orm:"rank,index=ri30_0_idx,index=ri30_2_idx,index=ri30_3_idx"`
	F4 *orm.TimeOfDay `orm:"row"`
	F5 uint32         `orm:"check,index=ri30_2_idx"`
	F6 *orm.Date      `orm:"limit"`
	F7 int16          `orm:"x"`
	F8 int16          `orm:"values,comment='it''s, ok'"`
}

func (Rand30V3) TableName() string { return "orm_rand_Mixed30" }

type Rand31V0 struct {
	ID int64
	F0 *float64   `orm:"limit,default=-0.25"`
	F1 *time.Time `orm:"type_"`
}

func (Rand31V0) TableName() string { return "orm_rand_31" }

type Rand31V1 struct {
	ID int64
	F0 *float64       `orm:"limit,default=-0.25"`
	F1 *time.Time     `orm:"type_"`
	F2 bool           `orm:"order"`
	F3 *time.Time     `orm:"primary"`
	F4 *orm.TimeOfDay `orm:"select"`
	F5 bool           `orm:"default_,comment='a ? $1 @b'"`
}

func (Rand31V1) TableName() string { return "orm_rand_31" }

type Rand31V2 struct {
	ID int64
	F0 *float64       `orm:"limit,default=-0.25"`
	F1 *time.Time     `orm:"type_"`
	F2 bool           `orm:"order"`
	F3 *time.Time     `orm:"primary"`
	F4 *orm.TimeOfDay `orm:"select"`
	F5 bool           `orm:"default_,comment='a ? $1 @b'"`
	F6 uint32         `orm:"name"`
	F7 uint32         `orm:"note,comment='it''s, ok'"`
	F8 *bool          `orm:"index"`
}

func (Rand31V2) TableName() string { return "orm_rand_31" }

type Rand31V3 struct {
	ID  int64
	F0  *float64                  `orm:"limit,default=-0.25"`
	F1  *time.Time                `orm:"type_,index=ri31_3_idx"`
	F2  bool                      `orm:"order"`
	F3  *time.Time                `orm:"primary"`
	F4  *orm.TimeOfDay            `orm:"select,index=ri31_3_idx"`
	F5  bool                      `orm:"default_,comment='a ? $1 @b'"`
	F6  uint32                    `orm:"name"`
	F7  uint32                    `orm:"note,comment='it''s, ok'"`
	F8  *bool                     `orm:"index"`
	F9  int64                     `orm:"from_date"`
	F10 *orm.JSON[map[string]int] `orm:"a1,comment=50% x; -- y"`
	F11 *orm.Date                 `orm:"key"`
}

func (Rand31V3) TableName() string { return "orm_rand_31" }

type Rand32V0 struct {
	ID int64
	F0 []byte                   `orm:"group"`
	F1 orm.JSON[map[string]int] `orm:"Mixed"`
	F2 time.Time                `orm:"check,comment='a ? $1 @b'"`
	F3 *int32                   `orm:"x,default=-5"`
	F4 *int32                   `orm:"count,default=-5"`
}

func (Rand32V0) TableName() string { return "orm_rand_32" }

type Rand32V1 struct {
	ID int64
	F0 []byte                   `orm:"group"`
	F1 orm.JSON[map[string]int] `orm:"Mixed"`
	F2 time.Time                `orm:"check,comment='a ? $1 @b',index=ri32_1_idx"`
	F3 *int32                   `orm:"x,default=-5,index=ri32_1_idx:desc"`
	F4 *int32                   `orm:"count,default=-5"`
	F5 *orm.TimeOfDay           `orm:"values,index=ri32_1_idx:desc"`
	F6 int32                    `orm:"primary,default=0,comment=ชื่อ: ไทย"`
	F7 *uint32                  `orm:"user"`
}

func (Rand32V1) TableName() string { return "orm_rand_32" }

type Rand32V2 struct {
	ID  int64
	F0  []byte                   `orm:"group"`
	F1  orm.JSON[map[string]int] `orm:"Mixed"`
	F2  time.Time                `orm:"check,comment='a ? $1 @b',index=ri32_1_idx"`
	F3  *int32                   `orm:"x,default=-5,index=ri32_1_idx:desc,index=ri32_2_idx:desc"`
	F4  *int32                   `orm:"count,default=-5"`
	F5  *orm.TimeOfDay           `orm:"values,index=ri32_1_idx:desc"`
	F6  int32                    `orm:"primary,default=0,comment=ชื่อ: ไทย"`
	F7  *uint32                  `orm:"user"`
	F8  *uint32                  `orm:"type_"`
	F9  int32                    `orm:"note,default=-5,comment='it''s, ok',index=ri32_2_idx:desc"`
	F10 *orm.TimeOfDay           `orm:"สถานะ"`
}

func (Rand32V2) TableName() string { return "orm_rand_32" }

type Rand32V3 struct {
	ID  int64
	F0  []byte                   `orm:"group"`
	F1  orm.JSON[map[string]int] `orm:"Mixed"`
	F2  time.Time                `orm:"check,comment='a ? $1 @b',index=ri32_1_idx"`
	F3  *int32                   `orm:"x,default=-5,index=ri32_1_idx:desc,index=ri32_2_idx:desc"`
	F4  *int32                   `orm:"count,default=-5"`
	F5  *orm.TimeOfDay           `orm:"values,index=ri32_1_idx:desc"`
	F6  int32                    `orm:"primary,default=0,comment=ชื่อ: ไทย"`
	F7  *uint32                  `orm:"user"`
	F8  *uint32                  `orm:"type_"`
	F9  int32                    `orm:"note,default=-5,comment='it''s, ok',index=ri32_2_idx:desc"`
	F10 *orm.TimeOfDay           `orm:"สถานะ"`
	F11 string                   `orm:"select,size=20,default=''"`
	F12 int64                    `orm:"desc"`
	F13 *time.Time               `orm:"ชื่อ_ไทย"`
}

func (Rand32V3) TableName() string { return "orm_rand_32" }

type Rand33V0 struct {
	ID uuid.UUID
	F0 int64          `orm:"สถานะ,index=ri33_0_idx:desc"`
	F1 *orm.TimeOfDay `orm:"size_,index=ri33_0_idx"`
}

func (Rand33V0) TableName() string { return "orm_rand_33" }

type Rand33V1 struct {
	ID uuid.UUID
	F0 int64          `orm:"สถานะ,index=ri33_0_idx:desc,index=ri33_1_idx"`
	F1 *orm.TimeOfDay `orm:"size_,index=ri33_0_idx"`
	F2 string         `orm:"a1,size=20,index=ri33_1_idx:desc"`
}

func (Rand33V1) TableName() string { return "orm_rand_33" }

type Rand33V2 struct {
	ID uuid.UUID
	F0 int64          `orm:"สถานะ,index=ri33_0_idx:desc,index=ri33_1_idx,index=ri33_2_idx"`
	F1 *orm.TimeOfDay `orm:"size_,index=ri33_0_idx,index=ri33_2_idx"`
	F2 string         `orm:"a1,size=20,index=ri33_1_idx:desc"`
	F3 *bool          `orm:"name,default=true"`
	F4 *orm.TimeOfDay `orm:"user,index=ri33_2_idx"`
	F5 *int16         `orm:"row"`
}

func (Rand33V2) TableName() string { return "orm_rand_33" }

type Rand33V3 struct {
	ID uuid.UUID
	F0 int64                     `orm:"สถานะ,index=ri33_0_idx:desc,index=ri33_1_idx,index=ri33_2_idx"`
	F1 *orm.TimeOfDay            `orm:"size_,index=ri33_0_idx,index=ri33_2_idx"`
	F2 string                    `orm:"a1,size=20,index=ri33_1_idx:desc,index=ri33_3_idx:desc"`
	F3 *bool                     `orm:"name,default=true"`
	F4 *orm.TimeOfDay            `orm:"user,index=ri33_2_idx"`
	F5 *int16                    `orm:"row"`
	F6 *orm.JSON[map[string]int] `orm:"count,comment='it''s, ok'"`
	F7 int32                     `orm:"index,comment=50% x; -- y"`
	F8 bool                      `orm:"rank,index=ri33_3_idx"`
	F9 *time.Time                `orm:"default_,index=ri33_3_idx"`
}

func (Rand33V3) TableName() string { return "orm_rand_33" }

type Rand34V0 struct {
	ID uuid.UUID
	F0 *bool      `orm:"size_,default=false,index=ri34_0_idx"`
	F1 *time.Time `orm:"rank,comment='a ? $1 @b',index=ri34_0_idx:desc"`
	F2 uint32     `orm:"HOSP"`
	F3 *int64     `orm:"values"`
	F4 int32      `orm:"order,default=7"`
}

func (Rand34V0) TableName() string { return "orm_rand_34" }

type Rand34V1 struct {
	ID uuid.UUID
	F0 *bool      `orm:"size_,default=false,index=ri34_0_idx"`
	F1 *time.Time `orm:"rank,comment='a ? $1 @b',index=ri34_0_idx:desc"`
	F2 uint32     `orm:"HOSP"`
	F3 *int64     `orm:"values"`
	F4 int32      `orm:"order,default=7"`
	F5 *int32     `orm:"type_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย"`
	F6 string     `orm:"name,size=20"`
	F7 int16      `orm:"user"`
	F8 uint32     `orm:"from_date"`
}

func (Rand34V1) TableName() string { return "orm_rand_34" }

type Rand34V2 struct {
	ID  uuid.UUID
	F0  *bool      `orm:"size_,default=false,index=ri34_0_idx"`
	F1  *time.Time `orm:"rank,comment='a ? $1 @b',index=ri34_0_idx:desc"`
	F2  uint32     `orm:"HOSP"`
	F3  *int64     `orm:"values,index=ri34_2_idx:desc"`
	F4  int32      `orm:"order,default=7"`
	F5  *int32     `orm:"type_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย"`
	F6  string     `orm:"name,size=20"`
	F7  int16      `orm:"user"`
	F8  uint32     `orm:"from_date"`
	F9  string     `orm:"x,size=50,default='it''s',index=ri34_2_idx:desc"`
	F10 *time.Time `orm:"limit"`
}

func (Rand34V2) TableName() string { return "orm_rand_34" }

type Rand34V3 struct {
	ID  uuid.UUID
	F0  *bool          `orm:"size_,default=false,index=ri34_0_idx"`
	F1  *time.Time     `orm:"rank,comment='a ? $1 @b',index=ri34_0_idx:desc"`
	F2  uint32         `orm:"HOSP,index=ri34_3_idx"`
	F3  *int64         `orm:"values,index=ri34_2_idx:desc"`
	F4  int32          `orm:"order,default=7,index=ri34_3_idx"`
	F5  *int32         `orm:"type_,oneof=1 2 -3,default=2,comment=ชื่อ: ไทย"`
	F6  string         `orm:"name,size=20"`
	F7  int16          `orm:"user"`
	F8  uint32         `orm:"from_date"`
	F9  string         `orm:"x,size=50,default='it''s',index=ri34_2_idx:desc"`
	F10 *time.Time     `orm:"limit"`
	F11 *orm.TimeOfDay `orm:"select"`
	F12 *orm.TimeOfDay `orm:"ชื่อ_ไทย"`
	F13 *orm.TimeOfDay `orm:"note,comment='a ? $1 @b'"`
}

func (Rand34V3) TableName() string { return "orm_rand_34" }

type Rand35V0 struct {
	ID uuid.UUID
	F0 *uuid.UUID    `orm:"from_date"`
	F1 int32         `orm:"select,oneof=1 2 -3,default=2"`
	F2 time.Time     `orm:"HOSP"`
	F3 orm.TimeOfDay `orm:"order"`
}

func (Rand35V0) TableName() string { return "orm_rand_35" }

type Rand35V1 struct {
	ID uuid.UUID
	F0 *uuid.UUID                `orm:"from_date"`
	F1 int32                     `orm:"select,oneof=1 2 -3,default=2"`
	F2 time.Time                 `orm:"HOSP,index=ri35_1_idx"`
	F3 orm.TimeOfDay             `orm:"order"`
	F4 *orm.JSON[map[string]int] `orm:"Mixed,comment='it''s, ok'"`
	F5 *orm.TimeOfDay            `orm:"group"`
	F6 bool                      `orm:"size_,comment=ชื่อ: ไทย"`
}

func (Rand35V1) TableName() string { return "orm_rand_35" }

type Rand35V2 struct {
	ID  uuid.UUID
	F0  *uuid.UUID                `orm:"from_date,index=ri35_2_idx:desc"`
	F1  int32                     `orm:"select,oneof=1 2 -3,default=2"`
	F2  time.Time                 `orm:"HOSP,index=ri35_1_idx"`
	F3  orm.TimeOfDay             `orm:"order"`
	F4  *orm.JSON[map[string]int] `orm:"Mixed,comment='it''s, ok'"`
	F5  *orm.TimeOfDay            `orm:"group"`
	F6  bool                      `orm:"size_,comment=ชื่อ: ไทย,index=ri35_2_idx"`
	F7  *orm.TimeOfDay            `orm:"default_"`
	F8  int16                     `orm:"สถานะ"`
	F9  *uuid.UUID                `orm:"values,comment=50% x; -- y"`
	F10 int64                     `orm:"a1"`
}

func (Rand35V2) TableName() string { return "orm_rand_35" }

type Rand35V3 struct {
	ID  uuid.UUID
	F0  *uuid.UUID                `orm:"from_date,index=ri35_2_idx:desc"`
	F1  int32                     `orm:"select,oneof=1 2 -3,default=2"`
	F2  time.Time                 `orm:"HOSP,index=ri35_1_idx"`
	F3  orm.TimeOfDay             `orm:"order"`
	F4  *orm.JSON[map[string]int] `orm:"Mixed,comment='it''s, ok'"`
	F5  *orm.TimeOfDay            `orm:"group"`
	F6  bool                      `orm:"size_,comment=ชื่อ: ไทย,index=ri35_2_idx"`
	F7  *orm.TimeOfDay            `orm:"default_"`
	F8  int16                     `orm:"สถานะ"`
	F9  *uuid.UUID                `orm:"values,comment=50% x; -- y"`
	F10 int64                     `orm:"a1"`
	F11 *uint32                   `orm:"user"`
}

func (Rand35V3) TableName() string { return "orm_rand_35" }

type Rand36V0 struct {
	ID int64
	F0 *orm.Date `orm:"ชื่อ_ไทย"`
	F1 time.Time `orm:"note"`
	F2 bool      `orm:"user,default=false,index=ri36_0_idx"`
}

func (Rand36V0) TableName() string { return "orm_rand_36" }

type Rand36V1 struct {
	ID int64
	F0 *orm.Date `orm:"ชื่อ_ไทย"`
	F1 time.Time `orm:"note"`
	F2 bool      `orm:"user,default=false,index=ri36_0_idx"`
	F3 int64     `orm:"สถานะ,comment=50% x; -- y"`
}

func (Rand36V1) TableName() string { return "orm_rand_36" }

type Rand36V2 struct {
	ID int64
	F0 *orm.Date `orm:"ชื่อ_ไทย"`
	F1 time.Time `orm:"note,index=ri36_2_idx"`
	F2 bool      `orm:"user,default=false,index=ri36_0_idx"`
	F3 int64     `orm:"สถานะ,comment=50% x; -- y,index=ri36_2_idx:desc"`
	F4 *bool     `orm:"size_"`
	F5 float64   `orm:"desc,default=1.5"`
}

func (Rand36V2) TableName() string { return "orm_rand_36" }

type Rand36V3 struct {
	ID int64
	F0 *orm.Date                 `orm:"ชื่อ_ไทย"`
	F1 time.Time                 `orm:"note,index=ri36_2_idx"`
	F2 bool                      `orm:"user,default=false,index=ri36_0_idx"`
	F3 int64                     `orm:"สถานะ,comment=50% x; -- y,index=ri36_2_idx:desc"`
	F4 *bool                     `orm:"size_,index=ri36_3_idx"`
	F5 float64                   `orm:"desc,default=1.5"`
	F6 *orm.JSON[map[string]int] `orm:"from_date"`
	F7 bool                      `orm:"limit,default=false"`
	F8 int32                     `orm:"key"`
	F9 int64                     `orm:"check"`
}

func (Rand36V3) TableName() string { return "orm_rand_36" }

type Rand37V0 struct {
	ID uuid.UUID
	F0 bool    `orm:"desc,index=ri37_0_idx"`
	F1 float64 `orm:"สถานะ"`
	F2 []byte  `orm:"ชื่อ_ไทย"`
}

func (Rand37V0) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V1 struct {
	ID uuid.UUID
	F0 bool           `orm:"desc,index=ri37_0_idx,index=ri37_1_idx"`
	F1 float64        `orm:"สถานะ"`
	F2 []byte         `orm:"ชื่อ_ไทย"`
	F3 *orm.TimeOfDay `orm:"from_date,index=ri37_1_idx"`
}

func (Rand37V1) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V2 struct {
	ID uuid.UUID
	F0 bool           `orm:"desc,index=ri37_0_idx,index=ri37_1_idx,index=ri37_2_idx"`
	F1 float64        `orm:"สถานะ"`
	F2 []byte         `orm:"ชื่อ_ไทย"`
	F3 *orm.TimeOfDay `orm:"from_date,index=ri37_1_idx,index=ri37_2_idx"`
	F4 *orm.Date      `orm:"primary"`
	F5 float64        `orm:"size_,default=-0.25,comment='it''s, ok'"`
	F6 int16          `orm:"user,default=0"`
}

func (Rand37V2) TableName() string { return "orm_rand_ตาราง37" }

type Rand37V3 struct {
	ID uuid.UUID
	F0 bool           `orm:"desc,index=ri37_0_idx,index=ri37_1_idx,index=ri37_2_idx"`
	F1 float64        `orm:"สถานะ"`
	F2 []byte         `orm:"ชื่อ_ไทย"`
	F3 *orm.TimeOfDay `orm:"from_date,index=ri37_1_idx,index=ri37_2_idx"`
	F4 *orm.Date      `orm:"primary"`
	F5 float64        `orm:"size_,default=-0.25,comment='it''s, ok'"`
	F6 int16          `orm:"user,default=0"`
	F7 *uuid.UUID     `orm:"check"`
}

func (Rand37V3) TableName() string { return "orm_rand_ตาราง37" }

type Rand38V0 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"size_"`
	F1 *string        `orm:"row,enum='it''s' 'x,y',default='it''s'"`
	F2 float64        `orm:"HOSP,default=-0.25"`
}

func (Rand38V0) TableName() string { return "orm_rand_ตาราง38" }

type Rand38V1 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"size_,index=ri38_1_idx"`
	F1 *string        `orm:"row,enum='it''s' 'x,y',default='it''s',index=ri38_1_idx"`
	F2 float64        `orm:"HOSP,default=-0.25"`
	F3 int16          `orm:"a1,oneof=1 2 -3,default=2"`
	F4 *float64       `orm:"values"`
	F5 *orm.TimeOfDay `orm:"default_,comment='a ? $1 @b',index=ri38_1_idx"`
}

func (Rand38V1) TableName() string { return "orm_rand_ตาราง38" }

type Rand38V2 struct {
	ID int64
	F0 *orm.TimeOfDay `orm:"size_,index=ri38_1_idx"`
	F1 *string        `orm:"row,enum='it''s' 'x,y',default='it''s',index=ri38_1_idx"`
	F2 float64        `orm:"HOSP,default=-0.25"`
	F3 int16          `orm:"a1,oneof=1 2 -3,default=2,index=ri38_2_idx"`
	F4 *float64       `orm:"values"`
	F5 *orm.TimeOfDay `orm:"default_,comment='a ? $1 @b',index=ri38_1_idx,index=ri38_2_idx"`
	F6 *orm.TimeOfDay `orm:"order"`
	F7 bool           `orm:"index"`
	F8 *float64       `orm:"primary"`
	F9 *int16         `orm:"type_,index=ri38_2_idx"`
}

func (Rand38V2) TableName() string { return "orm_rand_ตาราง38" }

type Rand38V3 struct {
	ID  int64
	F0  *orm.TimeOfDay `orm:"size_,index=ri38_1_idx"`
	F1  *string        `orm:"row,enum='it''s' 'x,y',default='it''s',index=ri38_1_idx,index=ri38_3_idx"`
	F2  float64        `orm:"HOSP,default=-0.25"`
	F3  int16          `orm:"a1,oneof=1 2 -3,default=2,index=ri38_2_idx"`
	F4  *float64       `orm:"values"`
	F5  *orm.TimeOfDay `orm:"default_,comment='a ? $1 @b',index=ri38_1_idx,index=ri38_2_idx,index=ri38_3_idx"`
	F6  *orm.TimeOfDay `orm:"order"`
	F7  bool           `orm:"index"`
	F8  *float64       `orm:"primary"`
	F9  *int16         `orm:"type_,index=ri38_2_idx"`
	F10 *orm.Date      `orm:"select,index=ri38_3_idx:desc"`
}

func (Rand38V3) TableName() string { return "orm_rand_ตาราง38" }

type Rand39V0 struct {
	ID int64
	F0 int32      `orm:"select,comment='a ? $1 @b',index=ri39_0_idx"`
	F1 *time.Time `orm:"สถานะ,index=ri39_0_idx"`
	F2 string     `orm:"limit,size=20,index=ri39_0_idx"`
}

func (Rand39V0) TableName() string { return "orm_rand order39" }

type Rand39V1 struct {
	ID int64
	F0 int32          `orm:"select,comment='a ? $1 @b',index=ri39_0_idx,index=ri39_1_idx:desc"`
	F1 *time.Time     `orm:"สถานะ,index=ri39_0_idx"`
	F2 string         `orm:"limit,size=20,index=ri39_0_idx,index=ri39_1_idx"`
	F3 string         `orm:"name,size=100"`
	F4 *time.Time     `orm:"rank"`
	F5 *orm.TimeOfDay `orm:"size_,comment='it''s, ok'"`
}

func (Rand39V1) TableName() string { return "orm_rand order39" }

type Rand39V2 struct {
	ID int64
	F0 int32          `orm:"select,comment='a ? $1 @b',index=ri39_0_idx,index=ri39_1_idx:desc"`
	F1 *time.Time     `orm:"สถานะ,index=ri39_0_idx"`
	F2 string         `orm:"limit,size=20,index=ri39_0_idx,index=ri39_1_idx"`
	F3 string         `orm:"name,size=100"`
	F4 *time.Time     `orm:"rank"`
	F5 *orm.TimeOfDay `orm:"size_,comment='it''s, ok'"`
	F6 int32          `orm:"user,oneof=1 2 -3,default=2"`
	F7 *int64         `orm:"index"`
	F8 *orm.Date      `orm:"ชื่อ_ไทย,comment=50% x; -- y"`
	F9 *orm.Date      `orm:"x,comment=ชื่อ: ไทย"`
}

func (Rand39V2) TableName() string { return "orm_rand order39" }

type Rand39V3 struct {
	ID  int64
	F0  int32          `orm:"select,comment='a ? $1 @b',index=ri39_0_idx,index=ri39_1_idx:desc"`
	F1  *time.Time     `orm:"สถานะ,index=ri39_0_idx"`
	F2  string         `orm:"limit,size=20,index=ri39_0_idx,index=ri39_1_idx"`
	F3  string         `orm:"name,size=100"`
	F4  *time.Time     `orm:"rank"`
	F5  *orm.TimeOfDay `orm:"size_,comment='it''s, ok'"`
	F6  int32          `orm:"user,oneof=1 2 -3,default=2,index=ri39_3_idx:desc"`
	F7  *int64         `orm:"index"`
	F8  *orm.Date      `orm:"ชื่อ_ไทย,comment=50% x; -- y,index=ri39_3_idx"`
	F9  *orm.Date      `orm:"x,comment=ชื่อ: ไทย"`
	F10 *int16         `orm:"a1"`
	F11 *orm.Date      `orm:"order"`
	F12 *int64         `orm:"row"`
	F13 *orm.TimeOfDay `orm:"desc,comment=50% x; -- y"`
}

func (Rand39V3) TableName() string { return "orm_rand order39" }

var randTables = [][]randModel{
	{randStep([]Rand0V0{{ID: uuid.NewV7(), F0: false, F1: orm.NewDate(1924, 2, 2), F2: -5, F3: "\\", F4: false}, {ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2099, 2, 21), F2: 0, F3: "A", F4: false}, {ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2049, 2, 8), F2: 1, F3: "a", F4: false}}), randStep([]Rand0V1{{ID: uuid.NewV7(), F0: true, F1: orm.NewDate(2005, 2, 5), F2: -9, F3: "A", F4: false, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 6}))}, {ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2041, 2, 9), F2: 7, F3: "a", F4: false}, {ID: uuid.NewV7(), F0: true, F1: orm.NewDate(1950, 2, 14), F2: 0, F3: "", F4: true, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5})))}}), randStep([]Rand0V2{{ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2048, 2, 11), F2: -9, F3: "it's", F4: true, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 5})), F7: false, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 9}))}, {ID: uuid.NewV7(), F0: true, F1: orm.NewDate(2073, 2, 1), F2: 2, F3: "a ", F4: false, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F7: true}, {ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2052, 2, 9), F2: 0, F3: "ก ไก่", F4: true, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F7: true, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 3}))}}), randStep([]Rand0V3{{ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2050, 2, 5), F2: 4, F3: "", F4: false, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 9})), F7: false, F9: 4, F10: 1.5}, {ID: uuid.NewV7(), F0: false, F1: orm.NewDate(2059, 2, 17), F2: 4, F3: "\\", F4: true, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 5})), F7: true, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 4})), F9: -6, F10: 1.5}, {ID: uuid.NewV7(), F0: true, F1: orm.NewDate(2010, 2, 19), F2: -8, F3: "a ", F4: true, F7: true, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 0})), F9: -6, F10: -2.25}})},
	{randStep([]Rand1V0{{F0: uuid.NewV7(), F1: []byte{0, 255, 80}, F2: orm.NewDate(1980, 2, 3), F3: []byte{0, 255, 179}, F4: []byte{0, 255, 197}}, {F0: uuid.NewV7(), F1: []byte{0, 255, 199}, F2: orm.NewDate(2050, 2, 10), F3: []byte{0, 255, 184}, F4: []byte{0, 255, 135}}, {F0: uuid.NewV7(), F1: []byte{0, 255, 97}, F2: orm.NewDate(1984, 2, 14), F3: []byte{0, 255, 63}, F4: []byte{0, 255, 65}}}), randStep([]Rand1V1{{F0: uuid.NewV7(), F1: []byte{0, 255, 194}, F2: orm.NewDate(2062, 2, 26), F3: []byte{0, 255, 22}, F4: []byte{0, 255, 220}}, {F0: uuid.NewV7(), F1: []byte{0, 255, 254}, F2: orm.NewDate(2094, 2, 23), F3: []byte{0, 255, 161}, F4: []byte{0, 255, 215}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {F0: uuid.NewV7(), F1: []byte{0, 255, 235}, F2: orm.NewDate(1904, 2, 8), F3: []byte{0, 255, 111}, F4: []byte{0, 255, 138}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}}), randStep([]Rand1V2{{F0: uuid.NewV7(), F1: []byte{0, 255, 73}, F2: orm.NewDate(1960, 2, 25), F3: []byte{0, 255, 199}, F4: []byte{0, 255, 22}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F6: -9223372036854775808, F7: 1e+300}, {F0: uuid.NewV7(), F1: []byte{0, 255, 62}, F2: orm.NewDate(1906, 2, 28), F3: []byte{0, 255, 58}, F4: []byte{0, 255, 246}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: 5, F7: 0, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}, {F0: uuid.NewV7(), F1: []byte{0, 255, 122}, F2: orm.NewDate(1927, 2, 18), F3: []byte{0, 255, 51}, F4: []byte{0, 255, 31}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F6: 0, F7: 0}}), randStep([]Rand1V3{{F0: uuid.NewV7(), F1: []byte{0, 255, 211}, F2: orm.NewDate(2091, 2, 6), F3: []byte{0, 255, 212}, F4: []byte{0, 255, 247}, F6: 9223372036854775807, F7: 1.5, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F10: new(time.Time(time.Date(2037, 3, 4, 5, 6, 7, 996872000, time.UTC))), F11: new(bool(true))}, {F0: uuid.NewV7(), F1: []byte{0, 255, 69}, F2: orm.NewDate(1968, 2, 25), F3: []byte{0, 255, 101}, F4: []byte{0, 255, 75}, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F6: 0, F7: -2.25, F8: new(uint32(4294967295)), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F10: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 932613000, time.UTC)))}, {F0: uuid.NewV7(), F1: []byte{0, 255, 11}, F2: orm.NewDate(1968, 2, 16), F3: []byte{0, 255, 195}, F4: []byte{0, 255, 102}, F6: 5, F7: 1.5, F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F10: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 735564000, time.UTC))), F11: new(bool(false))}})},
	{randStep([]Rand2V0{{F0: []byte{0, 255, 149}, F2: new(bool(false))}, {F0: []byte{0, 255, 3}}, {F0: []byte{0, 255, 194}, F1: new(uint32(0)), F2: new(bool(false))}}), randStep([]Rand2V1{{F0: []byte{0, 255, 76}, F2: new(bool(false)), F3: 1, F4: -32768, F5: 1.5, F6: new(uuid.UUID(uuid.NewV7()))}, {F0: []byte{0, 255, 215}, F1: new(uint32(0)), F2: new(bool(false)), F3: 1, F4: 32767, F5: 0}, {F0: []byte{0, 255, 92}, F1: new(uint32(4294967295)), F3: 2, F4: 0, F5: 1e+300}}), randStep([]Rand2V2{{F0: []byte{0, 255, 57}, F2: new(bool(true)), F3: -3, F4: 32767, F5: 0, F7: "it's", F8: false}, {F0: []byte{0, 255, 200}, F1: new(uint32(0)), F2: new(bool(true)), F3: 2, F4: -32768, F5: 1.5, F6: new(uuid.UUID(uuid.NewV7())), F7: "it's", F8: false}, {F0: []byte{0, 255, 189}, F1: new(uint32(0)), F2: new(bool(false)), F3: 2, F4: 0, F5: -2.25, F6: new(uuid.UUID(uuid.NewV7())), F7: "x,y", F8: false}}), randStep([]Rand2V3{{F0: []byte{0, 255, 78}, F2: new(bool(true)), F3: 1, F4: 0, F5: 1.5, F6: new(uuid.UUID(uuid.NewV7())), F7: "x,y", F8: true, F9: new(uuid.UUID(uuid.NewV7())), F11: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 84425000, time.UTC)))}, {F0: []byte{0, 255, 17}, F1: new(uint32(4294967295)), F2: new(bool(true)), F3: 1, F4: -32768, F5: 1e+300, F6: new(uuid.UUID(uuid.NewV7())), F7: "it's", F8: false, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {F0: []byte{0, 255, 102}, F1: new(uint32(4294967295)), F2: new(bool(true)), F3: -3, F4: 0, F5: 1.5, F6: new(uuid.UUID(uuid.NewV7())), F7: "x,y", F8: true, F9: new(uuid.UUID(uuid.NewV7())), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F11: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 943101000, time.UTC)))}})},
	{randStep([]Rand3V0{{F1: -8, F2: new(int32(2)), F3: -2.25, F4: ""}, {F0: new(orm.Date(orm.NewDate(2043, 2, 9))), F1: -9, F2: new(int32(-3)), F3: -2.25, F4: "ก ไก่"}, {F1: 4, F2: new(int32(-3)), F3: 0, F4: "a"}}), randStep([]Rand3V1{{F1: 6, F3: 1e+300, F4: "a"}, {F0: new(orm.Date(orm.NewDate(2061, 2, 13))), F1: -7, F2: new(int32(1)), F3: 1e+300, F4: "A", F5: new(string("A"))}, {F1: 3, F2: new(int32(-3)), F3: -2.25, F4: "23", F5: new(string("\\"))}}), randStep([]Rand3V2{{F0: new(orm.Date(orm.NewDate(2015, 2, 15))), F1: 1, F2: new(int32(1)), F3: 0, F4: "A", F5: new(string("13")), F6: new(float64(0)), F7: new(string("\\")), F8: -32768, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 2}))}, {F0: new(orm.Date(orm.NewDate(1902, 2, 4))), F1: -2, F3: 1.5, F4: "A", F5: new(string("77")), F6: new(float64(1.5)), F7: new(string("ก ไก่")), F8: -32768, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 9}))}, {F1: -6, F3: -2.25, F4: "ก ไก่", F5: new(string("ก ไก่")), F6: new(float64(-2.25)), F7: new(string("a ")), F8: -32768}}), randStep([]Rand3V3{{F1: -2, F2: new(int32(1)), F3: -2.25, F4: "27", F6: new(float64(1.5)), F7: new(string("a ")), F8: 32767, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 5})), F10: new(bool(false)), F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F12: 9223372036854775807, F13: true}, {F1: -9, F3: 0, F4: "it's", F6: new(float64(1e+300)), F8: 32767, F10: new(bool(true)), F12: 0, F13: false}, {F1: 5, F3: 1e+300, F4: "ก ไก่", F6: new(float64(-2.25)), F7: new(string("81")), F8: -32768, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 7})), F10: new(bool(true)), F12: 5, F13: false}})},
	{randStep([]Rand4V0{{F0: -2.25, F1: "ก", F2: orm.TimeOfDay{Hour: 8, Microsecond: 0}, F4: true}, {F0: 1e+300, F1: "ก", F2: orm.TimeOfDay{Hour: 14, Microsecond: 7}, F3: new(uint32(4294967295)), F4: false}, {F0: 1.5, F1: "ข ค", F2: orm.TimeOfDay{Hour: 5, Microsecond: 1}, F3: new(uint32(0)), F4: false}}), randStep([]Rand4V1{{F0: -2.25, F1: "ก", F2: orm.TimeOfDay{Hour: 10, Microsecond: 9}, F3: new(uint32(0)), F4: false, F6: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 107434000, time.UTC))), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 5}))}, {F0: 0, F1: "ข ค", F2: orm.TimeOfDay{Hour: 20, Microsecond: 7}, F4: false, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 0}))}, {F0: -2.25, F1: "ก", F2: orm.TimeOfDay{Hour: 1, Microsecond: 5}, F4: false, F5: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 137903000, time.UTC))), F6: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 943056000, time.UTC)))}}), randStep([]Rand4V2{{F0: 0, F1: "ข ค", F2: orm.TimeOfDay{Hour: 22, Microsecond: 1}, F3: new(uint32(4294967295)), F4: false, F6: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 183140000, time.UTC))), F8: 0, F9: -32768}, {F0: 1.5, F1: "ก", F2: orm.TimeOfDay{Hour: 22, Microsecond: 7}, F3: new(uint32(0)), F4: true, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 3})), F8: 0, F9: -32768}, {F0: 0, F1: "ก", F2: orm.TimeOfDay{Hour: 17, Microsecond: 3}, F4: true, F5: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 27571000, time.UTC))), F8: 0, F9: 0}}), randStep([]Rand4V3{{F0: 1e+300, F1: "ข ค", F2: orm.TimeOfDay{Hour: 14, Microsecond: 8}, F3: new(uint32(4294967295)), F4: true, F5: new(time.Time(time.Date(2020, 3, 4, 5, 6, 7, 210194000, time.UTC))), F6: new(time.Time(time.Date(2008, 3, 4, 5, 6, 7, 978103000, time.UTC))), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 2})), F8: 5, F9: -32768, F10: false, F11: "\\"}, {F0: 1.5, F1: "ก", F2: orm.TimeOfDay{Hour: 19, Microsecond: 0}, F3: new(uint32(0)), F4: true, F5: new(time.Time(time.Date(1991, 3, 4, 5, 6, 7, 912029000, time.UTC))), F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 5})), F8: 5, F9: -32768, F10: false, F11: "a "}, {F0: -2.25, F1: "ก", F2: orm.TimeOfDay{Hour: 18, Microsecond: 9}, F4: false, F5: new(time.Time(time.Date(2018, 3, 4, 5, 6, 7, 667648000, time.UTC))), F8: 5, F9: 32767, F10: false, F11: ""}})},
	{randStep([]Rand5V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 7})), F1: orm.NewDate(1937, 2, 11), F4: 32767}, {F1: orm.NewDate(1920, 2, 7), F4: -32768}, {F1: orm.NewDate(2087, 2, 11), F2: new(string("94")), F3: new(int64(0)), F4: 0}}), randStep([]Rand5V1{{F1: orm.NewDate(1952, 2, 17), F2: new(string("")), F3: new(int64(-9223372036854775808)), F4: 32767, F5: new(uuid.UUID(uuid.NewV7())), F6: new(bool(true))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 5})), F1: orm.NewDate(1916, 2, 28), F3: new(int64(9223372036854775807)), F4: 32767, F5: new(uuid.UUID(uuid.NewV7())), F6: new(bool(false)), F7: new(int64(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F1: orm.NewDate(1922, 2, 2), F2: new(string("\\")), F3: new(int64(-9223372036854775808)), F4: -32768, F6: new(bool(false))}}), randStep([]Rand5V2{{F1: orm.NewDate(2016, 2, 4), F2: new(string("A")), F3: new(int64(5)), F4: -32768, F5: new(uuid.UUID(uuid.NewV7())), F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 0})), F10: -2, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}, {F1: orm.NewDate(1972, 2, 9), F4: 0, F5: new(uuid.UUID(uuid.NewV7())), F10: 6, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 9})), F1: orm.NewDate(1959, 2, 6), F2: new(string("A")), F3: new(int64(9223372036854775807)), F4: 32767, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 7})), F10: -9, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}}), randStep([]Rand5V3{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 1})), F1: orm.NewDate(2083, 2, 14), F3: new(int64(5)), F4: -32768, F8: new(uuid.UUID(uuid.NewV7())), F10: 5}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 1})), F1: orm.NewDate(2079, 2, 25), F2: new(string("")), F3: new(int64(5)), F4: 32767, F6: new(bool(false)), F7: new(int64(9223372036854775807)), F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 6})), F10: 6}, {F1: orm.NewDate(1998, 2, 23), F3: new(int64(5)), F4: 32767, F5: new(uuid.UUID(uuid.NewV7())), F6: new(bool(false)), F8: new(uuid.UUID(uuid.NewV7())), F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 0})), F10: 6, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F12: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand6V0{{Ka: "k0", Kb: 1, F0: 5, F1: new(bool(true))}, {Ka: "k0", Kb: 2, F0: -9223372036854775808, F1: new(bool(true))}, {Ka: "k0", Kb: 3, F0: -9223372036854775808}}), randStep([]Rand6V1{{Ka: "k1", Kb: 1, F0: 0, F1: new(bool(true)), F2: -2.25, F3: 4294967295, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 5}))}, {Ka: "k1", Kb: 2, F0: 0, F2: 1.5, F3: 0, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {Ka: "k1", Kb: 3, F0: 5, F1: new(bool(true)), F2: -2.25, F3: 0}}), randStep([]Rand6V2{{Ka: "k2", Kb: 1, F0: 0, F2: -2.25, F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F6: new(int16(0))}, {Ka: "k2", Kb: 2, F0: 9223372036854775807, F1: new(bool(false)), F2: 1.5, F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F7: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k2", Kb: 3, F0: -9223372036854775808, F2: 0, F3: 0}}), randStep([]Rand6V3{{Ka: "k3", Kb: 1, F0: 0, F1: new(bool(true)), F2: -2.25, F3: 0, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 1})), F8: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 21335000, time.UTC))), F9: true}, {Ka: "k3", Kb: 2, F0: -9223372036854775808, F1: new(bool(true)), F2: 0, F3: 4294967295, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F7: new(uuid.UUID(uuid.NewV7())), F8: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 840736000, time.UTC))), F9: true}, {Ka: "k3", Kb: 3, F0: 5, F1: new(bool(true)), F2: 1e+300, F3: 0, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 1})), F8: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 145642000, time.UTC))), F9: true}})},
	{randStep([]Rand7V0{{ID: uuid.NewV7(), F1: new(float64(-2.25)), F2: time.Date(2026, 3, 4, 5, 6, 7, 926630000, time.UTC), F3: 0, F4: time.Date(2014, 3, 4, 5, 6, 7, 395454000, time.UTC)}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 382243000, time.UTC))), F1: new(float64(1e+300)), F2: time.Date(2017, 3, 4, 5, 6, 7, 948047000, time.UTC), F3: 32767, F4: time.Date(2021, 3, 4, 5, 6, 7, 285715000, time.UTC)}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 239321000, time.UTC))), F1: new(float64(0)), F2: time.Date(2023, 3, 4, 5, 6, 7, 763088000, time.UTC), F3: -32768, F4: time.Date(2022, 3, 4, 5, 6, 7, 501506000, time.UTC)}}), randStep([]Rand7V1{{ID: uuid.NewV7(), F1: new(float64(1e+300)), F2: time.Date(2034, 3, 4, 5, 6, 7, 331006000, time.UTC), F3: 32767, F4: time.Date(2027, 3, 4, 5, 6, 7, 538926000, time.UTC), F5: true, F8: 1}, {ID: uuid.NewV7(), F2: time.Date(1986, 3, 4, 5, 6, 7, 295594000, time.UTC), F3: -32768, F4: time.Date(1981, 3, 4, 5, 6, 7, 216827000, time.UTC), F5: false, F8: 1}, {ID: uuid.NewV7(), F1: new(float64(-2.25)), F2: time.Date(2009, 3, 4, 5, 6, 7, 811486000, time.UTC), F3: -32768, F4: time.Date(1997, 3, 4, 5, 6, 7, 587339000, time.UTC), F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: -5}}), randStep([]Rand7V2{{ID: uuid.NewV7(), F0: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 606416000, time.UTC))), F2: time.Date(1996, 3, 4, 5, 6, 7, 472961000, time.UTC), F3: -32768, F4: time.Date(2010, 3, 4, 5, 6, 7, 366323000, time.UTC), F5: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F8: 2, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 3})), F11: -9223372036854775808}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 25870000, time.UTC))), F2: time.Date(2011, 3, 4, 5, 6, 7, 360450000, time.UTC), F3: 32767, F4: time.Date(1992, 3, 4, 5, 6, 7, 234420000, time.UTC), F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F8: 8, F10: new(int64(5)), F11: -9223372036854775808}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(2027, 3, 4, 5, 6, 7, 805208000, time.UTC))), F2: time.Date(1971, 3, 4, 5, 6, 7, 126182000, time.UTC), F3: -32768, F4: time.Date(2018, 3, 4, 5, 6, 7, 888816000, time.UTC), F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F8: 5, F11: 5}}), randStep([]Rand7V3{{ID: uuid.NewV7(), F1: new(float64(1.5)), F2: time.Date(1993, 3, 4, 5, 6, 7, 772693000, time.UTC), F3: 0, F4: time.Date(2011, 3, 4, 5, 6, 7, 82032000, time.UTC), F5: false, F6: new(time.Time(time.Date(1999, 3, 4, 5, 6, 7, 886556000, time.UTC))), F8: -9, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 6})), F11: 9223372036854775807}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 482498000, time.UTC))), F1: new(float64(0)), F2: time.Date(1984, 3, 4, 5, 6, 7, 934379000, time.UTC), F3: -32768, F4: time.Date(1981, 3, 4, 5, 6, 7, 211359000, time.UTC), F5: true, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F8: -3, F10: new(int64(-9223372036854775808)), F11: 0}, {ID: uuid.NewV7(), F0: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 803548000, time.UTC))), F2: time.Date(1972, 3, 4, 5, 6, 7, 901644000, time.UTC), F3: -32768, F4: time.Date(1972, 3, 4, 5, 6, 7, 227497000, time.UTC), F5: false, F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F8: 7, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 7})), F11: 5, F12: new(orm.Date(orm.NewDate(1972, 2, 3)))}})},
	{randStep([]Rand8V0{{F0: new(float64(-2.25)), F1: orm.TimeOfDay{Hour: 2, Microsecond: 1}, F2: orm.NewDate(2024, 2, 26), F3: 0}, {F1: orm.TimeOfDay{Hour: 5, Microsecond: 3}, F2: orm.NewDate(1967, 2, 23), F3: -32768}, {F0: new(float64(-2.25)), F1: orm.TimeOfDay{Hour: 0, Microsecond: 2}, F2: orm.NewDate(1951, 2, 21), F3: -32768}}), randStep([]Rand8V1{{F1: orm.TimeOfDay{Hour: 17, Microsecond: 1}, F2: orm.NewDate(1988, 2, 27), F3: -32768, F5: new(uuid.UUID(uuid.NewV7())), F7: "21"}, {F0: new(float64(1.5)), F1: orm.TimeOfDay{Hour: 15, Microsecond: 8}, F2: orm.NewDate(2062, 2, 18), F3: -32768, F5: new(uuid.UUID(uuid.NewV7())), F6: new(int16(0)), F7: ""}, {F0: new(float64(-2.25)), F1: orm.TimeOfDay{Hour: 11, Microsecond: 9}, F2: orm.NewDate(1996, 2, 5), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F7: "a"}}), randStep([]Rand8V2{{F0: new(float64(1.5)), F1: orm.TimeOfDay{Hour: 21, Microsecond: 1}, F2: orm.NewDate(2011, 2, 2), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F6: new(int16(0)), F7: "a", F8: 0}, {F0: new(float64(-2.25)), F1: orm.TimeOfDay{Hour: 16, Microsecond: 3}, F2: orm.NewDate(2091, 2, 27), F3: 0, F6: new(int16(-32768)), F7: "a", F8: 0}, {F0: new(float64(1e+300)), F1: orm.TimeOfDay{Hour: 8, Microsecond: 3}, F2: orm.NewDate(1935, 2, 19), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F6: new(int16(0)), F7: "A", F8: 4294967295}}), randStep([]Rand8V3{{F1: orm.TimeOfDay{Hour: 6, Microsecond: 3}, F2: orm.NewDate(2033, 2, 8), F3: 0, F4: new(uuid.UUID(uuid.NewV7())), F7: "ก ไก่", F8: 0, F9: new(int16(-32768)), F10: 1e+300, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F12: new(orm.Date(orm.NewDate(2059, 2, 18)))}, {F0: new(float64(-2.25)), F1: orm.TimeOfDay{Hour: 9, Microsecond: 9}, F2: orm.NewDate(1991, 2, 5), F3: 32767, F4: new(uuid.UUID(uuid.NewV7())), F6: new(int16(0)), F7: "A", F8: 4294967295, F9: new(int16(-32768)), F10: 1e+300, F12: new(orm.Date(orm.NewDate(1903, 2, 19)))}, {F0: new(float64(0)), F1: orm.TimeOfDay{Hour: 17, Microsecond: 6}, F2: orm.NewDate(2010, 2, 4), F3: 32767, F5: new(uuid.UUID(uuid.NewV7())), F7: "A", F8: 0, F9: new(int16(-32768)), F10: 0, F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F12: new(orm.Date(orm.NewDate(1929, 2, 9)))}})},
	{randStep([]Rand9V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F1: 9223372036854775807, F2: new(int16(-32768))}, {F1: -9223372036854775808, F2: new(int16(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 2})), F1: 9223372036854775807}}), randStep([]Rand9V1{{F1: -9223372036854775808, F2: new(int16(-32768)), F3: 32767, F4: 5, F5: new(uuid.UUID(uuid.NewV7()))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 0})), F1: 5, F3: -32768, F4: 9223372036854775807}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 9})), F1: 0, F3: 32767, F4: 5}}), randStep([]Rand9V2{{F1: -9223372036854775808, F3: 0, F4: 5, F6: "", F8: "x,y", F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9})))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 0})), F1: 9223372036854775807, F2: new(int16(0)), F3: -32768, F4: 5, F6: "70", F8: "it's"}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 6})), F1: 0, F3: -32768, F4: 0, F5: new(uuid.UUID(uuid.NewV7())), F6: "ก ไก่", F8: "it's", F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}}), randStep([]Rand9V3{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 3})), F1: 0, F2: new(int16(0)), F3: 0, F4: 9223372036854775807, F5: new(uuid.UUID(uuid.NewV7())), F6: "a ", F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F8: "x,y", F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F12: new(uuid.UUID(uuid.NewV7()))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 6})), F1: 9223372036854775807, F3: 0, F4: 5, F6: "a ", F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F8: "x,y", F12: new(uuid.UUID(uuid.NewV7()))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 0})), F1: 5, F2: new(int16(0)), F3: -32768, F4: 0, F5: new(uuid.UUID(uuid.NewV7())), F6: "a", F8: "x,y", F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F10: new(uuid.UUID(uuid.NewV7())), F11: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F12: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand10V0{{Ka: "k0", Kb: 1, F0: 0, F1: new(time.Time(time.Date(2031, 3, 4, 5, 6, 7, 72927000, time.UTC)))}, {Ka: "k0", Kb: 2, F0: 4294967295, F1: new(time.Time(time.Date(1971, 3, 4, 5, 6, 7, 394871000, time.UTC)))}, {Ka: "k0", Kb: 3, F0: 0}}), randStep([]Rand10V1{{Ka: "k1", Kb: 1, F0: 0, F1: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 400059000, time.UTC))), F3: new(int16(0))}, {Ka: "k1", Kb: 2, F0: 0, F1: new(time.Time(time.Date(2016, 3, 4, 5, 6, 7, 391035000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: new(int16(-32768))}, {Ka: "k1", Kb: 3, F0: 4294967295, F2: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand10V2{{Ka: "k2", Kb: 1, F0: 0, F2: new(uuid.UUID(uuid.NewV7())), F3: new(int16(32767)), F4: -3}, {Ka: "k2", Kb: 2, F0: 0, F1: new(time.Time(time.Date(1990, 3, 4, 5, 6, 7, 206065000, time.UTC))), F3: new(int16(-32768)), F4: 1}, {Ka: "k2", Kb: 3, F0: 0, F1: new(time.Time(time.Date(1972, 3, 4, 5, 6, 7, 257818000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F3: new(int16(-32768)), F4: 2}}), randStep([]Rand10V3{{Ka: "k3", Kb: 1, F0: 4294967295, F1: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 521832000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F4: 1, F6: -32768, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 0})), F8: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 387635000, time.UTC)))}, {Ka: "k3", Kb: 2, F0: 4294967295, F2: new(uuid.UUID(uuid.NewV7())), F4: 1, F6: 0, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 3})), F8: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 445228000, time.UTC)))}, {Ka: "k3", Kb: 3, F0: 0, F1: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 895929000, time.UTC))), F2: new(uuid.UUID(uuid.NewV7())), F4: -3, F5: new(float64(0)), F6: -32768, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 7}))}})},
	{randStep([]Rand11V0{{F0: 0, F1: "\\", F2: new(uint32(4294967295)), F3: new(string("a"))}, {F0: 1e+300, F1: "59"}, {F0: 0, F1: "a", F3: new(string("b"))}}), randStep([]Rand11V1{{F0: -2.25, F1: "\\", F2: new(uint32(4294967295)), F5: new(uint32(4294967295))}, {F0: 1e+300, F1: "A", F3: new(string("a")), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 8})), F6: new(int16(-32768))}, {F0: -2.25, F1: "ก ไก่", F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 4}))}}), randStep([]Rand11V2{{F0: 1.5, F1: "\\", F2: new(uint32(4294967295)), F5: new(uint32(4294967295)), F7: "\\", F8: 4294967295}, {F0: -2.25, F1: "", F2: new(uint32(4294967295)), F3: new(string("b")), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 7})), F6: new(int16(0)), F7: "a ", F8: 4294967295}, {F0: 1e+300, F1: "", F2: new(uint32(4294967295)), F5: new(uint32(0)), F7: "", F8: 4294967295}}), randStep([]Rand11V3{{F0: 1e+300, F1: "\\", F2: new(uint32(4294967295)), F3: new(string("a")), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 3})), F6: new(int16(32767)), F7: "a ", F8: 4294967295, F9: new(orm.Date(orm.NewDate(1934, 2, 17))), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F11: "A", F12: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4})))}, {F0: 1.5, F1: "a ", F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 6})), F5: new(uint32(4294967295)), F7: "a", F8: 0, F9: new(orm.Date(orm.NewDate(2095, 2, 16))), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F11: "a", F12: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1})))}, {F0: 0, F1: "", F2: new(uint32(4294967295)), F7: "ก ไก่", F8: 4294967295, F11: "a ", F12: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0})))}})},
	{randStep([]Rand12V0{{ID: uuid.NewV7(), F0: -3, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 1}))}, {ID: uuid.NewV7(), F0: 7, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 8}))}, {ID: uuid.NewV7(), F0: 7}}), randStep([]Rand12V1{{ID: uuid.NewV7(), F0: 9, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 6}))}, {ID: uuid.NewV7(), F0: -3}, {ID: uuid.NewV7(), F0: -9}}), randStep([]Rand12V2{{ID: uuid.NewV7(), F0: 7, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 6})), F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 4})), F3: new(float64(1e+300))}, {ID: uuid.NewV7(), F0: 6, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 0})), F3: new(float64(0))}, {ID: uuid.NewV7(), F0: -6, F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 4})), F3: new(float64(-2.25))}}), randStep([]Rand12V3{{ID: uuid.NewV7(), F0: 0, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 9})), F3: new(float64(1.5)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 5})), F5: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 733436000, time.UTC)))}, {ID: uuid.NewV7(), F0: 9, F2: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 5})), F3: new(float64(1.5)), F5: new(time.Time(time.Date(1982, 3, 4, 5, 6, 7, 875379000, time.UTC)))}, {ID: uuid.NewV7(), F0: -7, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 5})), F3: new(float64(1e+300)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 4})), F5: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 736848000, time.UTC)))}})},
	{randStep([]Rand13V0{{F0: 4294967295, F1: new(string("")), F2: uuid.NewV7(), F3: new(string("ก")), F4: time.Date(1994, 3, 4, 5, 6, 7, 91370000, time.UTC)}, {F0: 4294967295, F1: new(string("a ")), F2: uuid.NewV7(), F4: time.Date(2037, 3, 4, 5, 6, 7, 617460000, time.UTC)}, {F0: 4294967295, F2: uuid.NewV7(), F3: new(string("ก")), F4: time.Date(2007, 3, 4, 5, 6, 7, 644974000, time.UTC)}}), randStep([]Rand13V1{{F0: 4294967295, F2: uuid.NewV7(), F4: time.Date(2033, 3, 4, 5, 6, 7, 553930000, time.UTC)}, {F0: 0, F2: uuid.NewV7(), F4: time.Date(1979, 3, 4, 5, 6, 7, 215384000, time.UTC), F5: new(orm.Date(orm.NewDate(2029, 2, 20))), F6: new(orm.Date(orm.NewDate(1925, 2, 7)))}, {F0: 0, F1: new(string("it's")), F2: uuid.NewV7(), F3: new(string("ก")), F4: time.Date(2010, 3, 4, 5, 6, 7, 78064000, time.UTC)}}), randStep([]Rand13V2{{F0: 4294967295, F1: new(string("")), F2: uuid.NewV7(), F4: time.Date(1975, 3, 4, 5, 6, 7, 575919000, time.UTC), F5: new(orm.Date(orm.NewDate(1906, 2, 12))), F6: new(orm.Date(orm.NewDate(2002, 2, 13))), F7: new(time.Time(time.Date(1981, 3, 4, 5, 6, 7, 183364000, time.UTC))), F8: 0}, {F0: 0, F2: uuid.NewV7(), F4: time.Date(1984, 3, 4, 5, 6, 7, 184070000, time.UTC), F5: new(orm.Date(orm.NewDate(2050, 2, 13))), F7: new(time.Time(time.Date(1976, 3, 4, 5, 6, 7, 292732000, time.UTC))), F8: 0}, {F0: 4294967295, F1: new(string("")), F2: uuid.NewV7(), F3: new(string("ก")), F4: time.Date(2002, 3, 4, 5, 6, 7, 284184000, time.UTC), F5: new(orm.Date(orm.NewDate(2082, 2, 23))), F6: new(orm.Date(orm.NewDate(2096, 2, 6))), F8: 0}}), randStep([]Rand13V3{{F0: 0, F2: uuid.NewV7(), F4: time.Date(2010, 3, 4, 5, 6, 7, 307137000, time.UTC), F8: 5, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 6}))}, {F0: 4294967295, F1: new(string("a ")), F2: uuid.NewV7(), F4: time.Date(1995, 3, 4, 5, 6, 7, 376747000, time.UTC), F5: new(orm.Date(orm.NewDate(2068, 2, 5))), F7: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 269046000, time.UTC))), F8: 9223372036854775807, F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 1})), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}, {F0: 0, F1: new(string("\\")), F2: uuid.NewV7(), F3: new(string("ก")), F4: time.Date(2006, 3, 4, 5, 6, 7, 322237000, time.UTC), F5: new(orm.Date(orm.NewDate(2050, 2, 7))), F6: new(orm.Date(orm.NewDate(1999, 2, 5))), F8: 5}})},
	{randStep([]Rand14V0{{Ka: "k0", Kb: 1, F0: time.Date(2008, 3, 4, 5, 6, 7, 232682000, time.UTC), F2: []byte{0, 255, 74}, F4: time.Date(1994, 3, 4, 5, 6, 7, 793402000, time.UTC)}, {Ka: "k0", Kb: 2, F0: time.Date(2007, 3, 4, 5, 6, 7, 846094000, time.UTC), F1: new(float64(-2.25)), F2: []byte{0, 255, 33}, F4: time.Date(2025, 3, 4, 5, 6, 7, 853182000, time.UTC)}, {Ka: "k0", Kb: 3, F0: time.Date(2011, 3, 4, 5, 6, 7, 750512000, time.UTC), F1: new(float64(-2.25)), F2: []byte{0, 255, 17}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(2024, 3, 4, 5, 6, 7, 855201000, time.UTC)}}), randStep([]Rand14V1{{Ka: "k1", Kb: 1, F0: time.Date(2008, 3, 4, 5, 6, 7, 932061000, time.UTC), F1: new(float64(0)), F2: []byte{0, 255, 250}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1978, 3, 4, 5, 6, 7, 897430000, time.UTC), F5: 0, F6: "ก ไก่", F7: false, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 4}))}, {Ka: "k1", Kb: 2, F0: time.Date(2004, 3, 4, 5, 6, 7, 684052000, time.UTC), F2: []byte{0, 255, 162}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1999, 3, 4, 5, 6, 7, 142077000, time.UTC), F5: 0, F6: "A", F7: true, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 2}))}, {Ka: "k1", Kb: 3, F0: time.Date(2016, 3, 4, 5, 6, 7, 607783000, time.UTC), F1: new(float64(1e+300)), F2: []byte{0, 255, 45}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1983, 3, 4, 5, 6, 7, 477081000, time.UTC), F5: 0, F6: "", F7: true, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 2}))}}), randStep([]Rand14V2{{Ka: "k2", Kb: 1, F0: time.Date(1978, 3, 4, 5, 6, 7, 856590000, time.UTC), F2: []byte{0, 255, 123}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1979, 3, 4, 5, 6, 7, 519923000, time.UTC), F5: 0, F6: "\\", F7: false, F10: 4294967295, F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 9}))}, {Ka: "k2", Kb: 2, F0: time.Date(1974, 3, 4, 5, 6, 7, 49044000, time.UTC), F1: new(float64(1.5)), F2: []byte{0, 255, 191}, F4: time.Date(2004, 3, 4, 5, 6, 7, 847152000, time.UTC), F5: 0, F6: "ก ไก่", F7: false, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 9})), F9: new(int16(-32768)), F10: 4294967295, F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 6}))}, {Ka: "k2", Kb: 3, F0: time.Date(1982, 3, 4, 5, 6, 7, 494437000, time.UTC), F1: new(float64(0)), F2: []byte{0, 255, 95}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(2005, 3, 4, 5, 6, 7, 247951000, time.UTC), F5: 4294967295, F6: "60", F7: false, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 7})), F9: new(int16(32767)), F10: 0, F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 9}))}}), randStep([]Rand14V3{{Ka: "k3", Kb: 1, F0: time.Date(2005, 3, 4, 5, 6, 7, 591722000, time.UTC), F2: []byte{0, 255, 186}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1971, 3, 4, 5, 6, 7, 25287000, time.UTC), F5: 0, F6: "24", F7: false, F9: new(int16(-32768)), F10: 0, F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 3})), F12: new(orm.Date(orm.NewDate(1973, 2, 19)))}, {Ka: "k3", Kb: 2, F0: time.Date(1973, 3, 4, 5, 6, 7, 894746000, time.UTC), F1: new(float64(1.5)), F2: []byte{0, 255, 57}, F3: new(uuid.UUID(uuid.NewV7())), F4: time.Date(1977, 3, 4, 5, 6, 7, 927234000, time.UTC), F5: 0, F6: "\\", F7: true, F9: new(int16(32767)), F10: 4294967295, F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 9})), F12: new(orm.Date(orm.NewDate(1923, 2, 4)))}, {Ka: "k3", Kb: 3, F0: time.Date(2024, 3, 4, 5, 6, 7, 788128000, time.UTC), F1: new(float64(-2.25)), F2: []byte{0, 255, 70}, F4: time.Date(2036, 3, 4, 5, 6, 7, 751458000, time.UTC), F5: 4294967295, F6: "91", F7: false, F8: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 1})), F9: new(int16(0)), F10: 0}})},
	{randStep([]Rand15V0{{ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 8}), F1: 0, F2: new(float64(-2.25)), F3: -1}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 6}), F1: 0, F3: -3}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 7}), F1: -32768, F3: 2}}), randStep([]Rand15V1{{ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 8}), F1: 0, F2: new(float64(0)), F3: 2, F4: new(orm.Date(orm.NewDate(1994, 2, 1)))}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 2}), F1: -32768, F2: new(float64(1.5)), F3: -9, F4: new(orm.Date(orm.NewDate(1996, 2, 23))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8})))}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 1}), F1: 0, F2: new(float64(0)), F3: -8, F4: new(orm.Date(orm.NewDate(1982, 2, 9))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7})))}}), randStep([]Rand15V2{{ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 7}), F1: 0, F3: 8, F4: new(orm.Date(orm.NewDate(2017, 2, 12))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F6: 0, F8: new(uuid.UUID(uuid.NewV7())), F9: -2}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 5}), F1: -32768, F3: 6, F6: 32767, F7: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 317709000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7())), F9: -2}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 0}), F1: -32768, F3: 2, F4: new(orm.Date(orm.NewDate(2079, 2, 12))), F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: 0, F7: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 878720000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7())), F9: 7}}), randStep([]Rand15V3{{ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 8}), F1: 0, F3: -8, F5: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F6: 0, F7: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 961450000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7())), F9: -9, F11: false, F12: -32768}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 8}), F1: -32768, F3: 2, F6: 32767, F7: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 171557000, time.UTC))), F8: new(uuid.UUID(uuid.NewV7())), F9: -8, F11: true, F12: 32767}, {ID: uuid.NewV7(), F0: orm.NewJSON(map[string]int{"a": 2}), F1: 0, F3: 8, F6: -32768, F8: new(uuid.UUID(uuid.NewV7())), F9: -2, F11: true, F12: 32767}})},
	{randStep([]Rand16V0{{F0: 32767, F1: orm.NewDate(2020, 2, 26), F2: orm.TimeOfDay{Hour: 19, Microsecond: 3}, F3: 0}, {F0: -32768, F1: orm.NewDate(2004, 2, 23), F2: orm.TimeOfDay{Hour: 22, Microsecond: 1}, F3: 1.5}, {F0: 0, F1: orm.NewDate(2068, 2, 21), F2: orm.TimeOfDay{Hour: 1, Microsecond: 2}, F3: 1.5}}), randStep([]Rand16V1{{F0: 0, F1: orm.NewDate(1983, 2, 21), F2: orm.TimeOfDay{Hour: 23, Microsecond: 4}, F3: 0, F4: 9223372036854775807}, {F0: 0, F1: orm.NewDate(2093, 2, 22), F2: orm.TimeOfDay{Hour: 11, Microsecond: 0}, F3: 1.5, F4: 9223372036854775807}, {F0: -32768, F1: orm.NewDate(2091, 2, 20), F2: orm.TimeOfDay{Hour: 16, Microsecond: 1}, F3: 0, F4: 5}}), randStep([]Rand16V2{{F0: -32768, F1: orm.NewDate(1906, 2, 18), F2: orm.TimeOfDay{Hour: 1, Microsecond: 1}, F3: -2.25, F4: 9223372036854775807, F5: 1.5, F6: 0, F7: "x,y", F8: 32767}, {F0: 0, F1: orm.NewDate(1975, 2, 25), F2: orm.TimeOfDay{Hour: 5, Microsecond: 5}, F3: 1e+300, F4: 5, F5: 0, F6: 9223372036854775807, F7: "it's", F8: 0}, {F0: 32767, F1: orm.NewDate(2045, 2, 19), F2: orm.TimeOfDay{Hour: 0, Microsecond: 5}, F3: 1e+300, F4: 0, F5: -2.25, F6: 9223372036854775807, F7: "it's", F8: 0}}), randStep([]Rand16V3{{F0: -32768, F1: orm.NewDate(1976, 2, 12), F2: orm.TimeOfDay{Hour: 12, Microsecond: 6}, F3: 1e+300, F4: -9223372036854775808, F5: 0, F6: -9223372036854775808, F7: "it's", F8: 0, F9: 32767, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2})))}, {F0: 32767, F1: orm.NewDate(2011, 2, 10), F2: orm.TimeOfDay{Hour: 18, Microsecond: 2}, F3: 0, F4: 0, F5: -2.25, F6: 0, F7: "it's", F8: -32768, F9: -32768}, {F0: -32768, F1: orm.NewDate(1965, 2, 20), F2: orm.TimeOfDay{Hour: 12, Microsecond: 3}, F3: -2.25, F4: 5, F5: 0, F6: 5, F7: "x,y", F8: -32768, F9: -32768, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6})))}})},
	{randStep([]Rand17V0{{Ka: "k0", Kb: 1, F0: 0, F1: uuid.NewV7(), F2: []byte{0, 255, 152}, F3: []byte{0, 255, 101}}, {Ka: "k0", Kb: 2, F0: 0, F1: uuid.NewV7(), F2: []byte{0, 255, 192}, F3: []byte{0, 255, 30}}, {Ka: "k0", Kb: 3, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 4}, F3: []byte{0, 255, 238}}}), randStep([]Rand17V1{{Ka: "k1", Kb: 1, F0: 0, F1: uuid.NewV7(), F2: []byte{0, 255, 76}, F3: []byte{0, 255, 253}, F5: true, F6: 6}, {Ka: "k1", Kb: 2, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 0}, F3: []byte{0, 255, 143}, F4: new(bool(true)), F5: false, F6: -5}, {Ka: "k1", Kb: 3, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 140}, F3: []byte{0, 255, 163}, F5: true, F6: -9}}), randStep([]Rand17V2{{Ka: "k2", Kb: 1, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 37}, F3: []byte{0, 255, 194}, F5: false, F6: -2, F7: 0, F8: 1.5, F9: new(int64(5))}, {Ka: "k2", Kb: 2, F0: 0, F1: uuid.NewV7(), F2: []byte{0, 255, 190}, F3: []byte{0, 255, 168}, F4: new(bool(true)), F5: false, F6: -1, F7: 0, F8: 1.5, F9: new(int64(-9223372036854775808))}, {Ka: "k2", Kb: 3, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 165}, F3: []byte{0, 255, 175}, F4: new(bool(true)), F5: true, F6: -7, F7: 4294967295, F8: -2.25}}), randStep([]Rand17V3{{Ka: "k3", Kb: 1, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 157}, F3: []byte{0, 255, 198}, F4: new(bool(true)), F5: false, F6: -9, F7: 4294967295, F8: -2.25, F9: new(int64(5)), F10: new(int32(-2)), F11: new(time.Time(time.Date(1978, 3, 4, 5, 6, 7, 384423000, time.UTC)))}, {Ka: "k3", Kb: 2, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 102}, F3: []byte{0, 255, 185}, F5: true, F6: 9, F7: 4294967295, F8: 1.5, F11: new(time.Time(time.Date(2029, 3, 4, 5, 6, 7, 712949000, time.UTC)))}, {Ka: "k3", Kb: 3, F0: 4294967295, F1: uuid.NewV7(), F2: []byte{0, 255, 11}, F3: []byte{0, 255, 147}, F4: new(bool(true)), F5: true, F6: 1, F7: 0, F8: 1.5, F9: new(int64(-9223372036854775808)), F11: new(time.Time(time.Date(1983, 3, 4, 5, 6, 7, 844730000, time.UTC)))}})},
	{randStep([]Rand18V0{{Ka: "k0", Kb: 1, F0: 1e+300}, {Ka: "k0", Kb: 2, F0: 0}, {Ka: "k0", Kb: 3, F0: 1e+300}}), randStep([]Rand18V1{{Ka: "k1", Kb: 1, F0: -2.25, F1: new(int64(9223372036854775807)), F2: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 995545000, time.UTC))), F3: new(int16(0))}, {Ka: "k1", Kb: 2, F0: 1.5, F2: new(time.Time(time.Date(1983, 3, 4, 5, 6, 7, 457651000, time.UTC))), F3: new(int16(32767))}, {Ka: "k1", Kb: 3, F0: 1e+300, F1: new(int64(9223372036854775807)), F2: new(time.Time(time.Date(2009, 3, 4, 5, 6, 7, 782185000, time.UTC)))}}), randStep([]Rand18V2{{Ka: "k2", Kb: 1, F0: 0, F1: new(int64(5)), F3: new(int16(-32768)), F5: "a"}, {Ka: "k2", Kb: 2, F0: 1e+300, F1: new(int64(5)), F2: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 430721000, time.UTC))), F3: new(int16(32767)), F5: ""}, {Ka: "k2", Kb: 3, F0: 1.5, F1: new(int64(5)), F2: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 21438000, time.UTC))), F4: new(uint32(4294967295)), F5: "a "}}), randStep([]Rand18V3{{Ka: "k3", Kb: 1, F0: -2.25, F1: new(int64(0)), F2: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 879635000, time.UTC))), F3: new(int16(-32768)), F4: new(uint32(4294967295)), F5: "A", F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F7: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 771919000, time.UTC))), F8: new(string("\\"))}, {Ka: "k3", Kb: 2, F0: 0, F1: new(int64(0)), F5: "72", F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F8: new(string("")), F9: new(uuid.UUID(uuid.NewV7()))}, {Ka: "k3", Kb: 3, F0: 1.5, F1: new(int64(9223372036854775807)), F5: "\\", F7: new(time.Time(time.Date(1978, 3, 4, 5, 6, 7, 13875000, time.UTC))), F9: new(uuid.UUID(uuid.NewV7()))}})},
	{randStep([]Rand19V0{{Ka: "k0", Kb: 1, F0: "32", F1: new(bool(false)), F2: new(float64(-2.25))}, {Ka: "k0", Kb: 2, F0: "17", F1: new(bool(true)), F3: new(uint32(0))}, {Ka: "k0", Kb: 3, F0: "\\"}}), randStep([]Rand19V1{{Ka: "k1", Kb: 1, F0: "a", F1: new(bool(true)), F2: new(float64(0)), F3: new(uint32(0)), F4: new(uint32(4294967295)), F5: -9223372036854775808, F6: "a"}, {Ka: "k1", Kb: 2, F0: "a", F1: new(bool(true)), F2: new(float64(1.5)), F3: new(uint32(4294967295)), F5: 0, F6: "ก ไก่"}, {Ka: "k1", Kb: 3, F0: "it's", F1: new(bool(false)), F2: new(float64(1e+300)), F5: 5, F6: "A"}}), randStep([]Rand19V2{{Ka: "k2", Kb: 1, F0: "", F2: new(float64(0)), F3: new(uint32(4294967295)), F4: new(uint32(4294967295)), F5: -9223372036854775808, F6: "98"}, {Ka: "k2", Kb: 2, F0: "A", F4: new(uint32(0)), F5: 9223372036854775807, F6: "84"}, {Ka: "k2", Kb: 3, F0: "a", F1: new(bool(true)), F2: new(float64(1e+300)), F5: 9223372036854775807, F6: "\\", F7: new(float64(1.5))}}), randStep([]Rand19V3{{Ka: "k3", Kb: 1, F0: "a ", F1: new(bool(true)), F2: new(float64(1.5)), F3: new(uint32(0)), F4: new(uint32(0)), F5: 5, F6: "ก ไก่", F7: new(float64(1.5)), F8: 0, F9: -2.25, F10: new(int64(-9223372036854775808))}, {Ka: "k3", Kb: 2, F0: "47", F1: new(bool(true)), F3: new(uint32(4294967295)), F4: new(uint32(0)), F5: 5, F6: "\\", F8: 0, F9: 0, F10: new(int64(5))}, {Ka: "k3", Kb: 3, F0: "ก ไก่", F1: new(bool(false)), F3: new(uint32(0)), F4: new(uint32(4294967295)), F5: -9223372036854775808, F6: "A", F7: new(float64(-2.25)), F8: -9223372036854775808, F9: 1.5}})},
	{randStep([]Rand20V0{{ID: uuid.NewV7(), F0: orm.NewDate(2068, 2, 26), F1: 6, F2: uuid.NewV7(), F3: new(string("51"))}, {ID: uuid.NewV7(), F0: orm.NewDate(2008, 2, 10), F1: -6, F2: uuid.NewV7(), F3: new(string("a "))}, {ID: uuid.NewV7(), F0: orm.NewDate(1914, 2, 3), F1: 6, F2: uuid.NewV7(), F3: new(string("27"))}}), randStep([]Rand20V1{{ID: uuid.NewV7(), F0: orm.NewDate(1930, 2, 9), F1: -7, F2: uuid.NewV7(), F3: new(string("it's")), F4: new(uuid.UUID(uuid.NewV7())), F5: 0, F6: 9223372036854775807, F7: new(orm.Date(orm.NewDate(1952, 2, 5)))}, {ID: uuid.NewV7(), F0: orm.NewDate(1983, 2, 20), F1: 0, F2: uuid.NewV7(), F3: new(string("a")), F4: new(uuid.UUID(uuid.NewV7())), F5: 0, F6: 5}, {ID: uuid.NewV7(), F0: orm.NewDate(2056, 2, 12), F1: 1, F2: uuid.NewV7(), F5: -32768, F6: 9223372036854775807, F7: new(orm.Date(orm.NewDate(2063, 2, 13)))}}), randStep([]Rand20V2{{ID: uuid.NewV7(), F0: orm.NewDate(2026, 2, 26), F1: 2, F2: uuid.NewV7(), F4: new(uuid.UUID(uuid.NewV7())), F5: 32767, F6: 9223372036854775807, F7: new(orm.Date(orm.NewDate(1991, 2, 17))), F8: new(string("91")), F9: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 594325000, time.UTC)))}, {ID: uuid.NewV7(), F0: orm.NewDate(2084, 2, 10), F1: 0, F2: uuid.NewV7(), F3: new(string("\\")), F5: -32768, F6: 9223372036854775807, F8: new(string("a ")), F9: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 546850000, time.UTC)))}, {ID: uuid.NewV7(), F0: orm.NewDate(1965, 2, 19), F1: 1, F2: uuid.NewV7(), F4: new(uuid.UUID(uuid.NewV7())), F5: 32767, F6: 5, F7: new(orm.Date(orm.NewDate(2086, 2, 25))), F9: new(time.Time(time.Date(1998, 3, 4, 5, 6, 7, 237824000, time.UTC)))}}), randStep([]Rand20V3{{ID: uuid.NewV7(), F0: orm.NewDate(2000, 2, 19), F1: 2, F2: uuid.NewV7(), F3: new(string("46")), F4: new(uuid.UUID(uuid.NewV7())), F5: 0, F6: 5, F8: new(string("ก ไก่")), F11: new(bool(true))}, {ID: uuid.NewV7(), F0: orm.NewDate(1972, 2, 2), F1: 0, F2: uuid.NewV7(), F3: new(string("")), F4: new(uuid.UUID(uuid.NewV7())), F5: 32767, F6: 5, F9: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 820148000, time.UTC))), F10: new(string("it's"))}, {ID: uuid.NewV7(), F0: orm.NewDate(1975, 2, 14), F1: 2, F2: uuid.NewV7(), F5: 0, F6: -9223372036854775808, F7: new(orm.Date(orm.NewDate(2065, 2, 18))), F8: new(string("it's")), F9: new(time.Time(time.Date(2003, 3, 4, 5, 6, 7, 314172000, time.UTC))), F11: new(bool(false))}})},
	{randStep([]Rand21V0{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "a"}, {ID: uuid.NewV7(), F1: "a"}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "a"}}), randStep([]Rand21V1{{ID: uuid.NewV7(), F1: "b", F2: 1.5, F3: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 982929000, time.UTC)))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "a", F2: 0, F3: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 181243000, time.UTC)))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "a", F2: 1e+300, F3: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 144141000, time.UTC)))}}), randStep([]Rand21V2{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "a", F2: 1.5, F4: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "b", F2: -2.25, F3: new(time.Time(time.Date(1975, 3, 4, 5, 6, 7, 792432000, time.UTC)))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "b", F2: 1.5, F3: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 150556000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand21V3{{ID: uuid.NewV7(), F1: "b", F2: -2.25, F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F8: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: "b", F2: 0, F4: new(uuid.UUID(uuid.NewV7())), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 1}))), F8: new(uuid.UUID(uuid.NewV7()))}, {ID: uuid.NewV7(), F1: "a", F2: 1.5, F3: new(time.Time(time.Date(2015, 3, 4, 5, 6, 7, 782491000, time.UTC))), F4: new(uuid.UUID(uuid.NewV7())), F5: new(uuid.UUID(uuid.NewV7())), F7: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3})))}})},
	{randStep([]Rand22V0{{F0: new(time.Time(time.Date(2003, 3, 4, 5, 6, 7, 55710000, time.UTC))), F1: -2.25, F2: 5, F3: uuid.NewV7()}, {F1: 1e+300, F2: -9223372036854775808, F3: uuid.NewV7()}, {F0: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 660964000, time.UTC))), F1: 1e+300, F2: 5, F3: uuid.NewV7()}}), randStep([]Rand22V1{{F1: 1e+300, F2: 9223372036854775807, F3: uuid.NewV7(), F4: 0, F5: true, F6: 4294967295, F7: 9223372036854775807}, {F0: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 317620000, time.UTC))), F1: -2.25, F2: 0, F3: uuid.NewV7(), F4: 4294967295, F5: false, F6: 4294967295, F7: -9223372036854775808}, {F0: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 249478000, time.UTC))), F1: 1e+300, F2: 5, F3: uuid.NewV7(), F4: 4294967295, F5: false, F6: 4294967295, F7: 9223372036854775807}}), randStep([]Rand22V2{{F0: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 245775000, time.UTC))), F1: 1.5, F2: -9223372036854775808, F3: uuid.NewV7(), F4: 4294967295, F5: true, F6: 0, F7: 0, F8: "21"}, {F0: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 990957000, time.UTC))), F1: 0, F2: 0, F3: uuid.NewV7(), F4: 4294967295, F5: true, F6: 4294967295, F7: 9223372036854775807, F8: "a", F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 0}))}, {F0: new(time.Time(time.Date(2033, 3, 4, 5, 6, 7, 275278000, time.UTC))), F1: -2.25, F2: 9223372036854775807, F3: uuid.NewV7(), F4: 4294967295, F5: true, F6: 0, F7: -9223372036854775808, F8: "a", F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 2}))}}), randStep([]Rand22V3{{F1: 1e+300, F2: 5, F3: uuid.NewV7(), F4: 0, F5: true, F6: 4294967295, F7: 0, F8: "A", F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 2})), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F12: -32768}, {F1: 1e+300, F2: 0, F3: uuid.NewV7(), F4: 4294967295, F5: false, F6: 0, F7: 0, F8: "", F9: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 2})), F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F11: new(uint32(0)), F12: 32767, F13: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 330162000, time.UTC)))}, {F1: 1e+300, F2: 5, F3: uuid.NewV7(), F4: 0, F5: true, F6: 4294967295, F7: 5, F8: "it's", F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 2}))), F11: new(uint32(4294967295)), F12: 32767}})},
	{randStep([]Rand23V0{{F0: 0}, {F0: 0, F1: new(float64(0))}, {F0: 32767}}), randStep([]Rand23V1{{F0: 0, F1: new(float64(0)), F3: true, F4: 3, F5: 4294967295}, {F0: -32768, F1: new(float64(1e+300)), F3: true, F4: -7, F5: 4294967295}, {F0: 32767, F1: new(float64(1.5)), F3: false, F4: 6, F5: 0}}), randStep([]Rand23V2{{F0: 0, F1: new(float64(-2.25)), F3: true, F4: -6, F5: 0, F7: 0}, {F0: -32768, F1: new(float64(0)), F3: false, F4: -5, F5: 4294967295, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 2})), F7: 0, F8: new(uuid.UUID(uuid.NewV7()))}, {F0: -32768, F1: new(float64(1.5)), F3: true, F4: -5, F5: 0, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 0})), F7: 0, F8: new(uuid.UUID(uuid.NewV7()))}}), randStep([]Rand23V3{{F0: 0, F3: true, F4: 8, F5: 4294967295, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 9})), F7: 9223372036854775807, F9: "", F10: new(bool(true))}, {F0: 0, F1: new(float64(1.5)), F3: false, F4: -3, F5: 4294967295, F7: 9223372036854775807, F8: new(uuid.UUID(uuid.NewV7())), F9: "it's"}, {F0: -32768, F1: new(float64(-2.25)), F3: false, F4: 5, F5: 4294967295, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 3})), F7: 5, F8: new(uuid.UUID(uuid.NewV7())), F9: "a"}})},
	{randStep([]Rand24V0{{F0: new(int32(4)), F1: new(string("\\")), F2: 9223372036854775807}, {F0: new(int32(8)), F2: 0}, {F0: new(int32(7)), F1: new(string("A")), F2: 5}}), randStep([]Rand24V1{{F0: new(int32(-9)), F1: new(string("A")), F2: 9223372036854775807, F3: "a "}, {F0: new(int32(-9)), F1: new(string("a")), F2: 5, F3: ""}, {F1: new(string("a")), F2: 5, F3: "\\", F4: new(int16(-3))}}), randStep([]Rand24V2{{F0: new(int32(-5)), F2: 9223372036854775807, F3: "it's", F4: new(int16(1)), F5: new(float64(1.5)), F6: -7, F7: new(int64(0))}, {F0: new(int32(2)), F1: new(string("ก ไก่")), F2: 0, F3: "ก ไก่", F4: new(int16(2)), F5: new(float64(0)), F6: 4, F7: new(int64(-9223372036854775808))}, {F0: new(int32(-9)), F1: new(string("A")), F2: 0, F3: "", F4: new(int16(1)), F5: new(float64(0)), F6: 1}}), randStep([]Rand24V3{{F0: new(int32(6)), F1: new(string("a ")), F2: 9223372036854775807, F3: "A", F6: 8, F7: new(int64(5)), F8: 4294967295, F9: 0}, {F1: new(string("A")), F2: 9223372036854775807, F3: "A", F4: new(int16(-3)), F5: new(float64(1e+300)), F6: 0, F8: 4294967295, F9: 0, F10: new(uuid.UUID(uuid.NewV7()))}, {F2: -9223372036854775808, F3: "it's", F6: 6, F7: new(int64(-9223372036854775808)), F8: 4294967295, F9: -9223372036854775808, F10: new(uuid.UUID(uuid.NewV7())), F11: new(orm.Date(orm.NewDate(2065, 2, 14)))}})},
	{randStep([]Rand25V0{{ID: uuid.NewV7(), F0: new(int32(-9)), F1: new(uint32(0))}, {ID: uuid.NewV7()}, {ID: uuid.NewV7(), F0: new(int32(-4))}}), randStep([]Rand25V1{{ID: uuid.NewV7(), F1: new(uint32(4294967295)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F3: new(uuid.UUID(uuid.NewV7())), F4: new(time.Time(time.Date(2024, 3, 4, 5, 6, 7, 477141000, time.UTC)))}, {ID: uuid.NewV7(), F1: new(uint32(0)), F4: new(time.Time(time.Date(1994, 3, 4, 5, 6, 7, 150082000, time.UTC)))}, {ID: uuid.NewV7(), F3: new(uuid.UUID(uuid.NewV7())), F4: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 279534000, time.UTC)))}}), randStep([]Rand25V2{{ID: uuid.NewV7(), F0: new(int32(-8)), F4: new(time.Time(time.Date(1995, 3, 4, 5, 6, 7, 5968000, time.UTC))), F5: "59", F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 3})), F7: 5, F8: new(int64(9223372036854775807))}, {ID: uuid.NewV7(), F0: new(int32(3)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F5: "it's", F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 9})), F7: -9223372036854775808, F8: new(int64(9223372036854775807))}, {ID: uuid.NewV7(), F1: new(uint32(4294967295)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F4: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 575460000, time.UTC))), F5: "\\", F7: 0}}), randStep([]Rand25V3{{ID: uuid.NewV7(), F1: new(uint32(0)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F4: new(time.Time(time.Date(1982, 3, 4, 5, 6, 7, 574845000, time.UTC))), F5: "it's", F7: 5, F8: new(int64(5)), F9: true}, {ID: uuid.NewV7(), F0: new(int32(8)), F1: new(uint32(4294967295)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F5: "\\", F7: 5, F9: true}, {ID: uuid.NewV7(), F1: new(uint32(0)), F2: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F3: new(uuid.UUID(uuid.NewV7())), F5: "ก ไก่", F7: 9223372036854775807, F9: true}})},
	{randStep([]Rand26V0{{F0: -9, F1: new(uuid.UUID(uuid.NewV7())), F2: new(uint32(0)), F3: orm.NewJSON(map[string]int{"a": 8}), F4: orm.NewDate(1985, 2, 5)}, {F0: -6, F1: new(uuid.UUID(uuid.NewV7())), F3: orm.NewJSON(map[string]int{"a": 0}), F4: orm.NewDate(2043, 2, 2)}, {F0: -3, F1: new(uuid.UUID(uuid.NewV7())), F3: orm.NewJSON(map[string]int{"a": 2}), F4: orm.NewDate(1927, 2, 2)}}), randStep([]Rand26V1{{F0: 0, F1: new(uuid.UUID(uuid.NewV7())), F2: new(uint32(4294967295)), F3: orm.NewJSON(map[string]int{"a": 7}), F4: orm.NewDate(2096, 2, 14), F6: new(float64(1e+300)), F7: new(int64(0))}, {F0: -7, F1: new(uuid.UUID(uuid.NewV7())), F3: orm.NewJSON(map[string]int{"a": 8}), F4: orm.NewDate(1977, 2, 26), F5: new(string("b")), F6: new(float64(1e+300)), F7: new(int64(5))}, {F0: -3, F1: new(uuid.UUID(uuid.NewV7())), F3: orm.NewJSON(map[string]int{"a": 2}), F4: orm.NewDate(1949, 2, 1), F5: new(string("a")), F7: new(int64(-9223372036854775808))}}), randStep([]Rand26V2{{F0: 9, F1: new(uuid.UUID(uuid.NewV7())), F2: new(uint32(4294967295)), F3: orm.NewJSON(map[string]int{"a": 1}), F4: orm.NewDate(1926, 2, 19), F6: new(float64(1.5)), F7: new(int64(-9223372036854775808)), F8: new(time.Time(time.Date(2012, 3, 4, 5, 6, 7, 770819000, time.UTC))), F9: 0, F10: false, F11: new(orm.Date(orm.NewDate(1953, 2, 10)))}, {F0: -2, F2: new(uint32(0)), F3: orm.NewJSON(map[string]int{"a": 3}), F4: orm.NewDate(2074, 2, 25), F5: new(string("a")), F6: new(float64(-2.25)), F7: new(int64(9223372036854775807)), F8: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 718187000, time.UTC))), F9: 1e+300, F10: true, F11: new(orm.Date(orm.NewDate(2099, 2, 3)))}, {F0: -1, F1: new(uuid.UUID(uuid.NewV7())), F2: new(uint32(4294967295)), F3: orm.NewJSON(map[string]int{"a": 9}), F4: orm.NewDate(2045, 2, 26), F5: new(string("b")), F6: new(float64(1.5)), F7: new(int64(9223372036854775807)), F8: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 74348000, time.UTC))), F9: -2.25, F10: false, F11: new(orm.Date(orm.NewDate(1910, 2, 25)))}}), randStep([]Rand26V3{{F0: -7, F3: orm.NewJSON(map[string]int{"a": 2}), F4: orm.NewDate(1965, 2, 9), F5: new(string("b")), F6: new(float64(1.5)), F8: new(time.Time(time.Date(2006, 3, 4, 5, 6, 7, 363913000, time.UTC))), F9: -2.25, F10: true, F12: new(uuid.UUID(uuid.NewV7())), F13: 0}, {F0: 7, F2: new(uint32(4294967295)), F3: orm.NewJSON(map[string]int{"a": 6}), F4: orm.NewDate(1924, 2, 17), F6: new(float64(1.5)), F7: new(int64(-9223372036854775808)), F8: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 27875000, time.UTC))), F9: 1e+300, F10: false, F13: 1.5}, {F0: -8, F2: new(uint32(0)), F3: orm.NewJSON(map[string]int{"a": 3}), F4: orm.NewDate(2007, 2, 1), F5: new(string("a")), F7: new(int64(9223372036854775807)), F9: 1e+300, F10: false, F11: new(orm.Date(orm.NewDate(1975, 2, 1))), F12: new(uuid.UUID(uuid.NewV7())), F13: -2.25}})},
	{randStep([]Rand27V0{{F1: uuid.NewV7()}, {F0: new(string("A")), F1: uuid.NewV7()}, {F1: uuid.NewV7()}}), randStep([]Rand27V1{{F0: new(string("a ")), F1: uuid.NewV7(), F2: 4294967295}, {F1: uuid.NewV7(), F2: 4294967295}, {F0: new(string("23")), F1: uuid.NewV7(), F2: 0}}), randStep([]Rand27V2{{F1: uuid.NewV7(), F2: 4294967295}, {F0: new(string("16")), F1: uuid.NewV7(), F2: 0, F3: new(uuid.UUID(uuid.NewV7()))}, {F0: new(string("56")), F1: uuid.NewV7(), F2: 4294967295}}), randStep([]Rand27V3{{F0: new(string("a")), F1: uuid.NewV7(), F2: 4294967295, F3: new(uuid.UUID(uuid.NewV7())), F4: false, F5: 1e+300}, {F0: new(string("")), F1: uuid.NewV7(), F2: 4294967295, F4: false, F5: -2.25}, {F0: new(string("a ")), F1: uuid.NewV7(), F2: 4294967295, F3: new(uuid.UUID(uuid.NewV7())), F4: false, F5: 0}})},
	{randStep([]Rand28V0{{F0: []byte{0, 255, 225}, F1: -2.25, F3: new(int64(5))}, {F0: []byte{0, 255, 98}, F1: -2.25, F3: new(int64(5))}, {F0: []byte{0, 255, 119}, F1: 0, F3: new(int64(9223372036854775807))}}), randStep([]Rand28V1{{F0: []byte{0, 255, 8}, F1: 1e+300, F2: new(string("A")), F4: new(uuid.UUID(uuid.NewV7())), F6: new(int64(0))}, {F0: []byte{0, 255, 102}, F1: 1e+300, F2: new(string("")), F4: new(uuid.UUID(uuid.NewV7())), F5: new(float64(1.5)), F6: new(int64(-9223372036854775808))}, {F0: []byte{0, 255, 217}, F1: 1e+300, F2: new(string("12")), F4: new(uuid.UUID(uuid.NewV7())), F5: new(float64(0))}}), randStep([]Rand28V2{{F0: []byte{0, 255, 35}, F1: 0, F2: new(string("")), F3: new(int64(5)), F5: new(float64(0)), F6: new(int64(-9223372036854775808)), F7: new(orm.Date(orm.NewDate(1999, 2, 23))), F8: new(float64(0))}, {F0: []byte{0, 255, 153}, F1: 1.5, F2: new(string("a ")), F5: new(float64(-2.25)), F7: new(orm.Date(orm.NewDate(2047, 2, 24))), F8: new(float64(1e+300))}, {F0: []byte{0, 255, 11}, F1: 0, F2: new(string("a")), F3: new(int64(5)), F4: new(uuid.UUID(uuid.NewV7())), F7: new(orm.Date(orm.NewDate(2014, 2, 15)))}}), randStep([]Rand28V3{{F0: []byte{0, 255, 134}, F1: 0, F2: new(string("ก ไก่")), F3: new(int64(0)), F4: new(uuid.UUID(uuid.NewV7())), F5: new(float64(-2.25)), F7: new(orm.Date(orm.NewDate(1971, 2, 13))), F8: new(float64(1e+300)), F9: new(int16(0)), F10: new(orm.Date(orm.NewDate(2050, 2, 5)))}, {F0: []byte{0, 255, 6}, F1: 1e+300, F2: new(string("a ")), F5: new(float64(-2.25)), F7: new(orm.Date(orm.NewDate(1902, 2, 23))), F8: new(float64(-2.25)), F9: new(int16(32767))}, {F0: []byte{0, 255, 225}, F1: 0, F3: new(int64(0)), F5: new(float64(-2.25)), F6: new(int64(-9223372036854775808)), F8: new(float64(1e+300)), F9: new(int16(32767)), F10: new(orm.Date(orm.NewDate(2004, 2, 19)))}})},
	{randStep([]Rand29V0{{Ka: "k0", Kb: 1, F0: time.Date(1984, 3, 4, 5, 6, 7, 220318000, time.UTC), F1: []byte{0, 255, 219}}, {Ka: "k0", Kb: 2, F0: time.Date(1977, 3, 4, 5, 6, 7, 391376000, time.UTC), F1: []byte{0, 255, 157}}, {Ka: "k0", Kb: 3, F0: time.Date(1975, 3, 4, 5, 6, 7, 433825000, time.UTC), F1: []byte{0, 255, 117}}}), randStep([]Rand29V1{{Ka: "k1", Kb: 1, F0: time.Date(2004, 3, 4, 5, 6, 7, 916797000, time.UTC), F1: []byte{0, 255, 9}, F3: 1.5, F4: 0}, {Ka: "k1", Kb: 2, F0: time.Date(2023, 3, 4, 5, 6, 7, 377024000, time.UTC), F1: []byte{0, 255, 217}, F2: new(bool(true)), F3: 0, F4: 1e+300}, {Ka: "k1", Kb: 3, F0: time.Date(1982, 3, 4, 5, 6, 7, 481580000, time.UTC), F1: []byte{0, 255, 187}, F3: 0, F4: 0}}), randStep([]Rand29V2{{Ka: "k2", Kb: 1, F0: time.Date(2016, 3, 4, 5, 6, 7, 566205000, time.UTC), F1: []byte{0, 255, 113}, F3: 1e+300, F4: 0, F6: -7}, {Ka: "k2", Kb: 2, F0: time.Date(2032, 3, 4, 5, 6, 7, 771956000, time.UTC), F1: []byte{0, 255, 136}, F2: new(bool(true)), F3: 1e+300, F4: 0, F6: -3}, {Ka: "k2", Kb: 3, F0: time.Date(1972, 3, 4, 5, 6, 7, 618617000, time.UTC), F1: []byte{0, 255, 180}, F3: 1e+300, F4: 1e+300, F6: -9, F7: new(time.Time(time.Date(2011, 3, 4, 5, 6, 7, 338965000, time.UTC)))}}), randStep([]Rand29V3{{Ka: "k3", Kb: 1, F0: time.Date(2000, 3, 4, 5, 6, 7, 561654000, time.UTC), F1: []byte{0, 255, 10}, F3: 1e+300, F4: 0, F6: -8, F7: new(time.Time(time.Date(2013, 3, 4, 5, 6, 7, 128332000, time.UTC))), F8: new(time.Time(time.Date(1997, 3, 4, 5, 6, 7, 615655000, time.UTC))), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F10: 1, F11: true}, {Ka: "k3", Kb: 2, F0: time.Date(1996, 3, 4, 5, 6, 7, 181673000, time.UTC), F1: []byte{0, 255, 235}, F2: new(bool(false)), F3: 1.5, F4: 1.5, F5: new(orm.Date(orm.NewDate(2017, 2, 20))), F6: -8, F7: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 75239000, time.UTC))), F8: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 447122000, time.UTC))), F9: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F10: -8, F11: false}, {Ka: "k3", Kb: 3, F0: time.Date(2001, 3, 4, 5, 6, 7, 596624000, time.UTC), F1: []byte{0, 255, 13}, F3: 1.5, F4: 0, F5: new(orm.Date(orm.NewDate(1982, 2, 21))), F6: -2, F10: 7, F11: true}})},
	{randStep([]Rand30V0{{F1: -2, F3: time.Date(2018, 3, 4, 5, 6, 7, 918113000, time.UTC)}, {F0: new(uuid.UUID(uuid.NewV7())), F1: 7, F3: time.Date(2021, 3, 4, 5, 6, 7, 119144000, time.UTC)}, {F1: -5, F3: time.Date(2028, 3, 4, 5, 6, 7, 839239000, time.UTC)}}), randStep([]Rand30V1{{F0: new(uuid.UUID(uuid.NewV7())), F1: 8, F2: new(int64(-9223372036854775808)), F3: time.Date(2016, 3, 4, 5, 6, 7, 252635000, time.UTC), F5: 0}, {F1: -9, F2: new(int64(5)), F3: time.Date(2017, 3, 4, 5, 6, 7, 532878000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 1})), F5: 4294967295}, {F0: new(uuid.UUID(uuid.NewV7())), F1: 9, F2: new(int64(-9223372036854775808)), F3: time.Date(1988, 3, 4, 5, 6, 7, 275885000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 3})), F5: 4294967295}}), randStep([]Rand30V2{{F0: new(uuid.UUID(uuid.NewV7())), F1: 4, F2: new(int64(-9223372036854775808)), F3: time.Date(2024, 3, 4, 5, 6, 7, 645474000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 3})), F5: 4294967295, F6: new(orm.Date(orm.NewDate(1927, 2, 18)))}, {F1: 5, F3: time.Date(2020, 3, 4, 5, 6, 7, 982836000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 4})), F5: 0, F6: new(orm.Date(orm.NewDate(2032, 2, 23)))}, {F1: -7, F2: new(int64(0)), F3: time.Date(1994, 3, 4, 5, 6, 7, 334117000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 0})), F5: 4294967295}}), randStep([]Rand30V3{{F0: new(uuid.UUID(uuid.NewV7())), F1: -5, F2: new(int64(-9223372036854775808)), F3: time.Date(2004, 3, 4, 5, 6, 7, 414105000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 5})), F5: 4294967295, F6: new(orm.Date(orm.NewDate(1945, 2, 26))), F7: -32768, F8: 0}, {F0: new(uuid.UUID(uuid.NewV7())), F1: 2, F3: time.Date(2037, 3, 4, 5, 6, 7, 764561000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 8})), F5: 0, F7: 32767, F8: -32768}, {F0: new(uuid.UUID(uuid.NewV7())), F1: 4, F3: time.Date(2017, 3, 4, 5, 6, 7, 621706000, time.UTC), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 4, Microsecond: 5})), F5: 4294967295, F6: new(orm.Date(orm.NewDate(1991, 2, 13))), F7: 0, F8: -32768}})},
	{randStep([]Rand31V0{{F0: new(float64(1.5))}, {F1: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 680126000, time.UTC)))}, {}}), randStep([]Rand31V1{{F0: new(float64(0)), F1: new(time.Time(time.Date(2003, 3, 4, 5, 6, 7, 625087000, time.UTC))), F2: false, F3: new(time.Time(time.Date(2007, 3, 4, 5, 6, 7, 783759000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 23, Microsecond: 1})), F5: true}, {F1: new(time.Time(time.Date(2000, 3, 4, 5, 6, 7, 910378000, time.UTC))), F2: false, F3: new(time.Time(time.Date(2002, 3, 4, 5, 6, 7, 15266000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 5, Microsecond: 9})), F5: false}, {F0: new(float64(1e+300)), F1: new(time.Time(time.Date(2034, 3, 4, 5, 6, 7, 214658000, time.UTC))), F2: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 1})), F5: true}}), randStep([]Rand31V2{{F0: new(float64(-2.25)), F1: new(time.Time(time.Date(2023, 3, 4, 5, 6, 7, 7069000, time.UTC))), F2: false, F3: new(time.Time(time.Date(2026, 3, 4, 5, 6, 7, 277077000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 0})), F5: true, F6: 4294967295, F7: 0}, {F0: new(float64(1e+300)), F1: new(time.Time(time.Date(2030, 3, 4, 5, 6, 7, 480291000, time.UTC))), F2: false, F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 2})), F5: false, F6: 0, F7: 4294967295, F8: new(bool(true))}, {F0: new(float64(0)), F2: false, F3: new(time.Time(time.Date(2003, 3, 4, 5, 6, 7, 343860000, time.UTC))), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 1})), F5: true, F6: 4294967295, F7: 4294967295}}), randStep([]Rand31V3{{F0: new(float64(-2.25)), F2: false, F5: true, F6: 0, F7: 0, F8: new(bool(true)), F9: -9223372036854775808, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 6}))), F11: new(orm.Date(orm.NewDate(2096, 2, 3)))}, {F0: new(float64(1.5)), F1: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 318611000, time.UTC))), F2: true, F3: new(time.Time(time.Date(1984, 3, 4, 5, 6, 7, 373482000, time.UTC))), F5: true, F6: 0, F7: 4294967295, F8: new(bool(false)), F9: 0, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F11: new(orm.Date(orm.NewDate(1930, 2, 6)))}, {F1: new(time.Time(time.Date(1979, 3, 4, 5, 6, 7, 712772000, time.UTC))), F2: true, F5: false, F6: 4294967295, F7: 4294967295, F8: new(bool(false)), F9: 0, F10: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F11: new(orm.Date(orm.NewDate(1974, 2, 15)))}})},
	{randStep([]Rand32V0{{F0: []byte{0, 255, 149}, F1: orm.NewJSON(map[string]int{"a": 7}), F2: time.Date(1976, 3, 4, 5, 6, 7, 77267000, time.UTC), F3: new(int32(4)), F4: new(int32(2))}, {F0: []byte{0, 255, 97}, F1: orm.NewJSON(map[string]int{"a": 5}), F2: time.Date(2037, 3, 4, 5, 6, 7, 817742000, time.UTC), F3: new(int32(2))}, {F0: []byte{0, 255, 57}, F1: orm.NewJSON(map[string]int{"a": 8}), F2: time.Date(1988, 3, 4, 5, 6, 7, 246616000, time.UTC), F3: new(int32(-3))}}), randStep([]Rand32V1{{F0: []byte{0, 255, 9}, F1: orm.NewJSON(map[string]int{"a": 6}), F2: time.Date(2028, 3, 4, 5, 6, 7, 459227000, time.UTC), F3: new(int32(-8)), F4: new(int32(6)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 8})), F6: 2}, {F0: []byte{0, 255, 46}, F1: orm.NewJSON(map[string]int{"a": 3}), F2: time.Date(2008, 3, 4, 5, 6, 7, 169549000, time.UTC), F3: new(int32(-4)), F4: new(int32(2)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 5})), F6: -3}, {F0: []byte{0, 255, 209}, F1: orm.NewJSON(map[string]int{"a": 9}), F2: time.Date(1976, 3, 4, 5, 6, 7, 667993000, time.UTC), F3: new(int32(9)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 9})), F6: 9, F7: new(uint32(0))}}), randStep([]Rand32V2{{F0: []byte{0, 255, 25}, F1: orm.NewJSON(map[string]int{"a": 5}), F2: time.Date(2019, 3, 4, 5, 6, 7, 458131000, time.UTC), F3: new(int32(-9)), F6: -9, F7: new(uint32(0)), F8: new(uint32(0)), F9: -6, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 2}))}, {F0: []byte{0, 255, 203}, F1: orm.NewJSON(map[string]int{"a": 9}), F2: time.Date(2019, 3, 4, 5, 6, 7, 182719000, time.UTC), F3: new(int32(0)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 6})), F6: 2, F8: new(uint32(0)), F9: -4, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 6}))}, {F0: []byte{0, 255, 221}, F1: orm.NewJSON(map[string]int{"a": 5}), F2: time.Date(2016, 3, 4, 5, 6, 7, 314653000, time.UTC), F4: new(int32(-1)), F6: -5, F9: -8, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 9}))}}), randStep([]Rand32V3{{F0: []byte{0, 255, 200}, F1: orm.NewJSON(map[string]int{"a": 5}), F2: time.Date(2031, 3, 4, 5, 6, 7, 288247000, time.UTC), F3: new(int32(3)), F4: new(int32(0)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 5})), F6: 4, F8: new(uint32(4294967295)), F9: 7, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 3})), F11: "A", F12: 5, F13: new(time.Time(time.Date(2010, 3, 4, 5, 6, 7, 806864000, time.UTC)))}, {F0: []byte{0, 255, 40}, F1: orm.NewJSON(map[string]int{"a": 1}), F2: time.Date(2027, 3, 4, 5, 6, 7, 708455000, time.UTC), F3: new(int32(-5)), F6: -3, F7: new(uint32(0)), F8: new(uint32(0)), F9: 9, F11: "a ", F12: 0}, {F0: []byte{0, 255, 15}, F1: orm.NewJSON(map[string]int{"a": 9}), F2: time.Date(2012, 3, 4, 5, 6, 7, 513861000, time.UTC), F3: new(int32(5)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 0})), F6: 2, F7: new(uint32(0)), F9: 2, F10: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 8})), F11: "A", F12: 5, F13: new(time.Time(time.Date(2036, 3, 4, 5, 6, 7, 472152000, time.UTC)))}})},
	{randStep([]Rand33V0{{ID: uuid.NewV7(), F0: 5}, {ID: uuid.NewV7(), F0: -9223372036854775808, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 0}))}, {ID: uuid.NewV7(), F0: 0, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 6}))}}), randStep([]Rand33V1{{ID: uuid.NewV7(), F0: 9223372036854775807, F2: "A"}, {ID: uuid.NewV7(), F0: 9223372036854775807, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 1})), F2: "a"}, {ID: uuid.NewV7(), F0: -9223372036854775808, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 4})), F2: "it's"}}), randStep([]Rand33V2{{ID: uuid.NewV7(), F0: -9223372036854775808, F2: "\\", F3: new(bool(true)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 6})), F5: new(int16(32767))}, {ID: uuid.NewV7(), F0: 5, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 8})), F2: "", F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 0})), F5: new(int16(32767))}, {ID: uuid.NewV7(), F0: 0, F2: "a ", F3: new(bool(false)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 2}))}}), randStep([]Rand33V3{{ID: uuid.NewV7(), F0: 9223372036854775807, F2: "", F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F7: -3, F8: false, F9: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 900095000, time.UTC)))}, {ID: uuid.NewV7(), F0: 9223372036854775807, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 8})), F2: "a ", F3: new(bool(true)), F5: new(int16(32767)), F7: -4, F8: true}, {ID: uuid.NewV7(), F0: 0, F1: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 0})), F2: "ก ไก่", F3: new(bool(true)), F4: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 9})), F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F7: -1, F8: true, F9: new(time.Time(time.Date(1992, 3, 4, 5, 6, 7, 404972000, time.UTC)))}})},
	{randStep([]Rand34V0{{ID: uuid.NewV7(), F0: new(bool(false)), F1: new(time.Time(time.Date(2014, 3, 4, 5, 6, 7, 651874000, time.UTC))), F2: 0, F4: -5}, {ID: uuid.NewV7(), F0: new(bool(true)), F1: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 984325000, time.UTC))), F2: 4294967295, F3: new(int64(-9223372036854775808)), F4: -2}, {ID: uuid.NewV7(), F0: new(bool(true)), F2: 0, F4: 4}}), randStep([]Rand34V1{{ID: uuid.NewV7(), F2: 4294967295, F4: -3, F5: new(int32(2)), F6: "A", F7: 32767, F8: 4294967295}, {ID: uuid.NewV7(), F1: new(time.Time(time.Date(2032, 3, 4, 5, 6, 7, 736028000, time.UTC))), F2: 0, F3: new(int64(0)), F4: 0, F6: "39", F7: -32768, F8: 4294967295}, {ID: uuid.NewV7(), F0: new(bool(true)), F2: 4294967295, F3: new(int64(9223372036854775807)), F4: 4, F5: new(int32(-3)), F6: "", F7: -32768, F8: 4294967295}}), randStep([]Rand34V2{{ID: uuid.NewV7(), F2: 4294967295, F4: -2, F5: new(int32(2)), F6: "36", F7: 0, F8: 0, F9: "a "}, {ID: uuid.NewV7(), F1: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 992959000, time.UTC))), F2: 0, F4: 4, F5: new(int32(1)), F6: "a ", F7: -32768, F8: 4294967295, F9: "it's"}, {ID: uuid.NewV7(), F2: 0, F3: new(int64(5)), F4: -5, F5: new(int32(1)), F6: "a", F7: -32768, F8: 4294967295, F9: ""}}), randStep([]Rand34V3{{ID: uuid.NewV7(), F1: new(time.Time(time.Date(2001, 3, 4, 5, 6, 7, 775723000, time.UTC))), F2: 0, F4: -8, F6: "", F7: -32768, F8: 4294967295, F9: "a", F10: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 881254000, time.UTC))), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 6}))}, {ID: uuid.NewV7(), F0: new(bool(true)), F1: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 958606000, time.UTC))), F2: 4294967295, F3: new(int64(-9223372036854775808)), F4: -5, F6: "a ", F7: 32767, F8: 0, F9: "it's", F10: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 316349000, time.UTC))), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 3})), F12: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 8})), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 6, Microsecond: 4}))}, {ID: uuid.NewV7(), F1: new(time.Time(time.Date(1980, 3, 4, 5, 6, 7, 566388000, time.UTC))), F2: 0, F3: new(int64(5)), F4: -4, F6: "it's", F7: -32768, F8: 4294967295, F9: "42", F10: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 464463000, time.UTC))), F11: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 4})), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 5}))}})},
	{randStep([]Rand35V0{{ID: uuid.NewV7(), F1: 2, F2: time.Date(1977, 3, 4, 5, 6, 7, 689007000, time.UTC), F3: orm.TimeOfDay{Hour: 22, Microsecond: 7}}, {ID: uuid.NewV7(), F1: -3, F2: time.Date(1987, 3, 4, 5, 6, 7, 385255000, time.UTC), F3: orm.TimeOfDay{Hour: 9, Microsecond: 4}}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: 2, F2: time.Date(2004, 3, 4, 5, 6, 7, 458731000, time.UTC), F3: orm.TimeOfDay{Hour: 20, Microsecond: 2}}}), randStep([]Rand35V1{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: -3, F2: time.Date(1983, 3, 4, 5, 6, 7, 879982000, time.UTC), F3: orm.TimeOfDay{Hour: 14, Microsecond: 8}, F6: true}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: -3, F2: time.Date(2016, 3, 4, 5, 6, 7, 109084000, time.UTC), F3: orm.TimeOfDay{Hour: 9, Microsecond: 4}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 3, Microsecond: 5})), F6: false}, {ID: uuid.NewV7(), F1: 2, F2: time.Date(1993, 3, 4, 5, 6, 7, 322000000, time.UTC), F3: orm.TimeOfDay{Hour: 10, Microsecond: 4}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 7}))), F6: true}}), randStep([]Rand35V2{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: 1, F2: time.Date(2031, 3, 4, 5, 6, 7, 634329000, time.UTC), F3: orm.TimeOfDay{Hour: 14, Microsecond: 3}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 8}))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 22, Microsecond: 7})), F6: true, F8: 0, F9: new(uuid.UUID(uuid.NewV7())), F10: 9223372036854775807}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: -3, F2: time.Date(2022, 3, 4, 5, 6, 7, 29756000, time.UTC), F3: orm.TimeOfDay{Hour: 8, Microsecond: 6}, F6: true, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 0})), F8: -32768, F9: new(uuid.UUID(uuid.NewV7())), F10: -9223372036854775808}, {ID: uuid.NewV7(), F1: 2, F2: time.Date(2020, 3, 4, 5, 6, 7, 247870000, time.UTC), F3: orm.TimeOfDay{Hour: 0, Microsecond: 2}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 3}))), F6: false, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 9})), F8: 32767, F9: new(uuid.UUID(uuid.NewV7())), F10: 5}}), randStep([]Rand35V3{{ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: -3, F2: time.Date(2034, 3, 4, 5, 6, 7, 369805000, time.UTC), F3: orm.TimeOfDay{Hour: 7, Microsecond: 6}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 5}))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 9})), F6: true, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 12, Microsecond: 7})), F8: 0, F10: 0, F11: new(uint32(4294967295))}, {ID: uuid.NewV7(), F1: -3, F2: time.Date(1984, 3, 4, 5, 6, 7, 64678000, time.UTC), F3: orm.TimeOfDay{Hour: 6, Microsecond: 8}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 9}))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 21, Microsecond: 4})), F6: false, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 18, Microsecond: 5})), F8: 32767, F9: new(uuid.UUID(uuid.NewV7())), F10: 0, F11: new(uint32(0))}, {ID: uuid.NewV7(), F0: new(uuid.UUID(uuid.NewV7())), F1: 2, F2: time.Date(2026, 3, 4, 5, 6, 7, 813545000, time.UTC), F3: orm.TimeOfDay{Hour: 0, Microsecond: 3}, F4: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 4}))), F6: false, F7: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 7})), F8: -32768, F10: 5, F11: new(uint32(4294967295))}})},
	{randStep([]Rand36V0{{F0: new(orm.Date(orm.NewDate(1946, 2, 25))), F1: time.Date(1996, 3, 4, 5, 6, 7, 819956000, time.UTC), F2: false}, {F0: new(orm.Date(orm.NewDate(2043, 2, 9))), F1: time.Date(2023, 3, 4, 5, 6, 7, 811034000, time.UTC), F2: false}, {F1: time.Date(1987, 3, 4, 5, 6, 7, 243394000, time.UTC), F2: true}}), randStep([]Rand36V1{{F1: time.Date(2022, 3, 4, 5, 6, 7, 582314000, time.UTC), F2: true, F3: 0}, {F1: time.Date(1971, 3, 4, 5, 6, 7, 707404000, time.UTC), F2: false, F3: 9223372036854775807}, {F1: time.Date(1987, 3, 4, 5, 6, 7, 857763000, time.UTC), F2: true, F3: 5}}), randStep([]Rand36V2{{F1: time.Date(2023, 3, 4, 5, 6, 7, 339317000, time.UTC), F2: false, F3: 5, F4: new(bool(true)), F5: 1.5}, {F0: new(orm.Date(orm.NewDate(1940, 2, 21))), F1: time.Date(1976, 3, 4, 5, 6, 7, 121101000, time.UTC), F2: true, F3: 5, F5: 1e+300}, {F0: new(orm.Date(orm.NewDate(2012, 2, 3))), F1: time.Date(2027, 3, 4, 5, 6, 7, 793566000, time.UTC), F2: true, F3: -9223372036854775808, F4: new(bool(true)), F5: 1e+300}}), randStep([]Rand36V3{{F0: new(orm.Date(orm.NewDate(1938, 2, 15))), F1: time.Date(1977, 3, 4, 5, 6, 7, 321347000, time.UTC), F2: true, F3: -9223372036854775808, F5: -2.25, F7: true, F8: 9, F9: -9223372036854775808}, {F1: time.Date(2003, 3, 4, 5, 6, 7, 846063000, time.UTC), F2: true, F3: 0, F5: 1.5, F7: false, F8: 7, F9: 5}, {F1: time.Date(1998, 3, 4, 5, 6, 7, 541270000, time.UTC), F2: false, F3: 0, F4: new(bool(true)), F5: 1.5, F6: new(orm.JSON[map[string]int](orm.NewJSON(map[string]int{"a": 0}))), F7: true, F8: -2, F9: 9223372036854775807}})},
	{randStep([]Rand37V0{{ID: uuid.NewV7(), F0: false, F1: -2.25, F2: []byte{0, 255, 43}}, {ID: uuid.NewV7(), F0: false, F1: 0, F2: []byte{0, 255, 1}}, {ID: uuid.NewV7(), F0: true, F1: 0, F2: []byte{0, 255, 95}}}), randStep([]Rand37V1{{ID: uuid.NewV7(), F0: true, F1: -2.25, F2: []byte{0, 255, 141}}, {ID: uuid.NewV7(), F0: false, F1: 1.5, F2: []byte{0, 255, 68}}, {ID: uuid.NewV7(), F0: true, F1: 1e+300, F2: []byte{0, 255, 245}, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 9}))}}), randStep([]Rand37V2{{ID: uuid.NewV7(), F0: true, F1: -2.25, F2: []byte{0, 255, 3}, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 7, Microsecond: 7})), F5: 1e+300, F6: 32767}, {ID: uuid.NewV7(), F0: false, F1: 1.5, F2: []byte{0, 255, 16}, F4: new(orm.Date(orm.NewDate(2017, 2, 7))), F5: 1.5, F6: -32768}, {ID: uuid.NewV7(), F0: true, F1: 1e+300, F2: []byte{0, 255, 92}, F5: -2.25, F6: 32767}}), randStep([]Rand37V3{{ID: uuid.NewV7(), F0: false, F1: 0, F2: []byte{0, 255, 24}, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 4})), F4: new(orm.Date(orm.NewDate(2038, 2, 19))), F5: -2.25, F6: 32767}, {ID: uuid.NewV7(), F0: true, F1: 1e+300, F2: []byte{0, 255, 117}, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 2})), F5: 1e+300, F6: -32768}, {ID: uuid.NewV7(), F0: false, F1: 0, F2: []byte{0, 255, 90}, F3: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 9, Microsecond: 7})), F4: new(orm.Date(orm.NewDate(1963, 2, 13))), F5: -2.25, F6: -32768}})},
	{randStep([]Rand38V0{{F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 3})), F2: 0}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 8, Microsecond: 4})), F1: new(string("x,y")), F2: 1.5}, {F1: new(string("x,y")), F2: 1e+300}}), randStep([]Rand38V1{{F1: new(string("it's")), F2: -2.25, F3: -3, F4: new(float64(-2.25))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 13, Microsecond: 0})), F2: 1e+300, F3: 1, F4: new(float64(1e+300)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 1}))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 15, Microsecond: 0})), F1: new(string("x,y")), F2: 1.5, F3: 2, F4: new(float64(1e+300))}}), randStep([]Rand38V2{{F1: new(string("x,y")), F2: 0, F3: -3, F4: new(float64(0)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 1, Microsecond: 5})), F7: true, F9: new(int16(-32768))}, {F2: 1.5, F3: 2, F4: new(float64(0)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 9})), F7: true, F8: new(float64(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 20, Microsecond: 2})), F1: new(string("x,y")), F2: 1.5, F3: 2, F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 3})), F7: true, F8: new(float64(1e+300))}}), randStep([]Rand38V3{{F1: new(string("x,y")), F2: 0, F3: 2, F4: new(float64(0)), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 2})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 16, Microsecond: 7})), F7: true, F8: new(float64(-2.25)), F10: new(orm.Date(orm.NewDate(2022, 2, 14)))}, {F1: new(string("it's")), F2: 1e+300, F3: 1, F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 2})), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 17, Microsecond: 5})), F7: true, F9: new(int16(0))}, {F0: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 5})), F1: new(string("x,y")), F2: -2.25, F3: -3, F4: new(float64(0)), F6: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 0, Microsecond: 9})), F7: true, F8: new(float64(-2.25)), F9: new(int16(32767)), F10: new(orm.Date(orm.NewDate(2075, 2, 21)))}})},
	{randStep([]Rand39V0{{F0: 4, F2: "\\"}, {F0: 2, F1: new(time.Time(time.Date(2035, 3, 4, 5, 6, 7, 576407000, time.UTC))), F2: ""}, {F0: 0, F2: ""}}), randStep([]Rand39V1{{F0: 5, F1: new(time.Time(time.Date(2004, 3, 4, 5, 6, 7, 840019000, time.UTC))), F2: "a", F3: "A", F4: new(time.Time(time.Date(1986, 3, 4, 5, 6, 7, 503462000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 5}))}, {F0: -2, F1: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 447344000, time.UTC))), F2: "it's", F3: "\\", F4: new(time.Time(time.Date(2025, 3, 4, 5, 6, 7, 851636000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 10, Microsecond: 4}))}, {F0: -1, F1: new(time.Time(time.Date(2019, 3, 4, 5, 6, 7, 579309000, time.UTC))), F2: "\\", F3: "a", F4: new(time.Time(time.Date(1989, 3, 4, 5, 6, 7, 754543000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 14, Microsecond: 8}))}}), randStep([]Rand39V2{{F0: 5, F1: new(time.Time(time.Date(2028, 3, 4, 5, 6, 7, 648113000, time.UTC))), F2: "it's", F3: "\\", F4: new(time.Time(time.Date(1981, 3, 4, 5, 6, 7, 728436000, time.UTC))), F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 2, Microsecond: 3})), F6: -3, F7: new(int64(5)), F9: new(orm.Date(orm.NewDate(2096, 2, 26)))}, {F0: 9, F2: "it's", F3: "ก ไก่", F5: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 19, Microsecond: 8})), F6: 2, F9: new(orm.Date(orm.NewDate(2012, 2, 16)))}, {F0: 2, F1: new(time.Time(time.Date(1987, 3, 4, 5, 6, 7, 384073000, time.UTC))), F2: "\\", F3: "a", F6: -3, F7: new(int64(9223372036854775807)), F8: new(orm.Date(orm.NewDate(2039, 2, 26)))}}), randStep([]Rand39V3{{F0: -5, F1: new(time.Time(time.Date(1993, 3, 4, 5, 6, 7, 632043000, time.UTC))), F2: "a", F3: "a ", F4: new(time.Time(time.Date(1977, 3, 4, 5, 6, 7, 630966000, time.UTC))), F6: -3, F8: new(orm.Date(orm.NewDate(2033, 2, 15))), F9: new(orm.Date(orm.NewDate(1989, 2, 4))), F11: new(orm.Date(orm.NewDate(2060, 2, 6))), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 9}))}, {F0: 3, F1: new(time.Time(time.Date(1988, 3, 4, 5, 6, 7, 299332000, time.UTC))), F2: "a ", F3: "it's", F4: new(time.Time(time.Date(2005, 3, 4, 5, 6, 7, 270130000, time.UTC))), F6: -3, F7: new(int64(5)), F8: new(orm.Date(orm.NewDate(2099, 2, 28))), F11: new(orm.Date(orm.NewDate(1986, 2, 17))), F13: new(orm.TimeOfDay(orm.TimeOfDay{Hour: 11, Microsecond: 0}))}, {F0: 5, F1: new(time.Time(time.Date(2021, 3, 4, 5, 6, 7, 706023000, time.UTC))), F2: "a ", F3: "a", F6: 1, F8: new(orm.Date(orm.NewDate(2097, 2, 8))), F9: new(orm.Date(orm.NewDate(2030, 2, 27))), F10: new(int16(-32768)), F12: new(int64(5))}})},
}
