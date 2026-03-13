package entity

type Nutrient struct {
	Name string
	Unit string
}

var SupportedNutrients = []Nutrient{
	{Name: "钙", Unit: "mg/d"},
	{Name: "铁", Unit: "mg/d"},
	{Name: "锌", Unit: "mg/d"},
	{Name: "碘", Unit: "ug/d"},
	{Name: "维生素A", Unit: "ugRAE/d"},
	{Name: "维生素C", Unit: "mg/d"},
	{Name: "维生素E", Unit: "mgα-TE/d"},
	{Name: "维生素B1", Unit: "mg/d"},
	{Name: "维生素B2", Unit: "mg/d"},
	{Name: "叶酸", Unit: "ugDFE/d"},
	{Name: "尼克酸", Unit: "mgNE/d"},
}
