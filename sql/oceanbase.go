package sql

import (
	"database/sql"
	"fmt"

	obAna "github.com/bytebase/omni/oceanbase/analysis"
)

import omniAna "github.com/bytebase/omni/analysis"

type ObConnProperty struct {
	Host   string
	Port   int
	User   string
	Pass   string
	DbName string
}

func Parse(sql string) {
	parse, err := obAna.Engine.Parse("select * from oceanbase")
	if err != nil {
		panic(err)
	}
	obAna.Engine.Explain("select * from oceanbase", omniAna.ExplainFormatJSON)
	print(parse)
}

func TestConnection(conn *ObConnProperty) (string, error) {
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%d)/?charset=utf8", conn.User, conn.Pass, conn.Host, conn.Port)
	db, err := sql.Open("mysql", dsn)
	if err != nil {
		return "", err
	}
	defer db.Close()
	row := db.QueryRow("select version()")
	var version string
	if err := row.Scan(&version); err != nil {
		return "", err
	}
	return version, nil
}
