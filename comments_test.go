package orm

import (
	"strings"
	"testing"
)

func TestColumnLine(t *testing.T) {
	text := "CREATE TABLE `x` (\n  `id` bigint(20) NOT NULL AUTO_INCREMENT,\n  `a` varchar(20) COLLATE utf8mb4_bin DEFAULT 'a, ''b',\n" +
		"  `up` datetime DEFAULT current_timestamp() ON UPDATE current_timestamp(),\n  `sum` int GENERATED ALWAYS AS (`id` + 1) VIRTUAL,\n" +
		"  `lim` int DEFAULT NULL CHECK (`lim` > 0),\n  `hid` int /*!80023 INVISIBLE */,\n  `odd` varchar(9) DEFAULT 'a\n',\n  `semi` varchar(9) DEFAULT ';',\n" +
		"  `cr` varchar(9) DEFAULT 'a\rb',\n  `old` int COMMENT 'x',\n  `last` int DEFAULT NULL\n) ENGINE=InnoDB"
	for name, want := range map[string]string{
		"id": "bigint(20) NOT NULL AUTO_INCREMENT", "a": "varchar(20) COLLATE utf8mb4_bin DEFAULT 'a, ''b'",
		"up":  "datetime DEFAULT current_timestamp() ON UPDATE current_timestamp()",
		"sum": "", "lim": "", "hid": "", "odd": "", "semi": "", "cr": "", "old": "", "none": "", "last": "int DEFAULT NULL",
	} {
		if want != "" {
			want = "`" + name + "` " + want
		}
		if got := columnLine(text, "`"+name+"`"); got != want {
			t.Errorf("%s: %q, want %q", name, got, want)
		}
	}
}

func TestDraftKeepsTextInItsComment(t *testing.T) {
	dr := &draft{d: Postgres, notes: []string{"a\rDROP TABLE x;\nDROP"}, todos: []string{"b\rDROP TABLE y;\nDROP"}}
	if s := dr.String(); strings.Contains(s, "\r") || strings.Contains(s, "\nDROP") {
		t.Errorf("%q", s)
	}
}

func TestBadCommentIsANote(t *testing.T) {
	dr := &draft{d: Postgres}
	for _, c := range []string{"a\\b", "a\nb", "a\xffb"} {
		m := &model{table: "x", cols: []column{{name: "a", tag: fieldTag{comment: c}}}}
		dr.stmts, dr.notes = nil, nil
		if dr.writeComments(m, []dbComment{{Name: "a", Can: true}}); len(dr.stmts) != 0 || len(dr.notes) != 1 || len(dr.todos) != 0 {
			t.Errorf("%q: %q %q %q", c, dr.stmts, dr.notes, dr.todos)
		}
	}
}
