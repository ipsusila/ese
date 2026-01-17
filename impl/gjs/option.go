package gjs

type FieldNameMapperType int

const (
	UncapFieldNameMapper FieldNameMapperType = iota
	TagFieldNameMapper
)

var (
	mapperName = map[FieldNameMapperType]string{
		UncapFieldNameMapper: "uncapitalised",
		TagFieldNameMapper:   "tag",
	}
)

func (m FieldNameMapperType) String() string {
	return mapperName[m]
}

type TagMapperOption struct {
	Tag         string `json:"tag"`
	UncapMethod bool   `json:"uncapMethod"`
}

type ModulesOption struct {
	Includes []string `json:"includes"`
	Excludes []string `json:"excludes"`
}

type Option struct {
	NodeCompatibility bool                `json:"nodeCompatibility"`
	FieldNameMapper   FieldNameMapperType `json:"fieldNameMapper"`
	TagMapperOption   TagMapperOption     `json:"tagMapperOption"`
	CoreModules       ModulesOption       `json:"coreModules"`
}
