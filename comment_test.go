package orm

import (
	"strings"
	"testing"
)

type commentPatient struct {
	ID    int64  `orm:"pk,comment=รหัส"`
	HN    string `orm:"size=20,comment='เลข HN, ไม่ซ้ำ'"`
	Note  string `orm:"note,size=50,default='-',comment='patient''s note; -- ok?'"`
	Old   string `gorm:"size:10;comment:from GORM"`
	Plain string `orm:"size=10"`
}

func (commentPatient) TableName() string { return "app.comment_patients" }

type commentNamed struct {
	ID    int64
	Other string `orm:"comment"`
}

func (commentNamed) TableName() string { return "comment_named" }

type commentBad struct {
	ID    int64
	Slash string `orm:"size=9,comment=a\\b"`
	Line  string `gorm:"size:9;comment:a\nb"`
	UTF8  string `orm:"size=9,comment=\xff"`
}

func (commentBad) TableName() string { return "comment_bad" }

func TestDraftComments(t *testing.T) {
	pg := draftOf(t, Postgres, commentPatient{}, problem{fix: fixTable})
	for _, want := range []string{
		`COMMENT ON COLUMN "app"."comment_patients"."id" IS 'รหัส';`,
		`COMMENT ON COLUMN "app"."comment_patients"."hn" IS 'เลข HN, ไม่ซ้ำ';`,
		`COMMENT ON COLUMN "app"."comment_patients"."note" IS 'patient''s note; -- ok?';`,
		`COMMENT ON COLUMN "app"."comment_patients"."old" IS 'from GORM';`,
	} {
		if !strings.Contains(pg, want) {
			t.Errorf("no %s in\n%s", want, pg)
		}
	}
	if strings.Count(pg, "COMMENT") != 4 {
		t.Errorf("got\n%s", pg)
	}
	for _, d := range []Dialect{MySQL, MariaDB} {
		my := draftOf(t, d, commentPatient{}, problem{fix: fixTable})
		for _, want := range []string{
			"AUTO_INCREMENT COMMENT 'รหัส',",
			"DEFAULT '-' COMMENT 'patient''s note; -- ok?',",
			"NOT NULL COMMENT 'from GORM',",
		} {
			if !strings.Contains(my, want) {
				t.Errorf("%s: no %s in\n%s", d, want, my)
			}
		}
		if strings.Contains(my, "COMMENT ON") {
			t.Errorf("%s: got\n%s", d, my)
		}
	}
	add := draftOf(t, Postgres, commentPatient{}, problem{fix: fixColumn, ref: 1})
	if strings.Count(add, ";\n") != 2 || strings.Index(add, "ADD COLUMN") > strings.Index(add, "COMMENT ON") {
		t.Errorf("got\n%s", add)
	}
	if got := draftOf(t, Postgres, commentNamed{}, problem{fix: fixTable}); !strings.Contains(got, `"comment" TEXT`) {
		t.Errorf("a column named comment: got\n%s", got)
	}
	bad := draftOf(t, Postgres, commentBad{}, problem{fix: fixTable})
	if strings.Contains(bad, "CREATE") || strings.Count(bad, "its comment") != 3 {
		t.Errorf("got\n%s", bad)
	}
}

func TestUnquoteComment(t *testing.T) {
	for in, want := range map[string]string{"a b": "a b", "'a, b'": "a, b", "'it''s'": "it's", "''''": "'"} {
		if got, err := unquoteComment(in); err != nil || got != want {
			t.Errorf("%s: got %q %v", in, got, err)
		}
	}
	for _, in := range []string{"", "''", "'", "'a", "'a'b'", "'''"} {
		if got, err := unquoteComment(in); err == nil {
			t.Errorf("%s: got %q, want an error", in, got)
		}
	}
}
