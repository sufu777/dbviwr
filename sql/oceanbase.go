package sql

import (
	obAna "github.com/bytebase/omni/oceanbase/analysis"
)

import omniAna "github.com/bytebase/omni/analysis"

func Parse(sql string) {
	parse, err := obAna.Engine.Parse("select * from oceanbase")
	if err != nil {
		panic(err)
	}
	obAna.Engine.Explain("select * from oceanbase", omniAna.ExplainFormatJSON)
	print(parse)
}
