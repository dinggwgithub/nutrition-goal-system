package data

import "heterogeneous-group-nutrition/internal/model/entity"

var CalciumData = &entity.NutrientData{
	Name: "钙",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 400, UL: 1500, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 500, UL: 2000, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 500, UL: 2000, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 500, UL: 2000, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 500, UL: 2000, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 600, UL: 2000, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 600, UL: 2000, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 700, UL: 2000, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 700, UL: 2000, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 800, UL: 2000, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var IronData = &entity.NutrientData{
	Name: "铁",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 25, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 30, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 8, UL: 30, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 8, UL: 30, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 8, UL: 35, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 8, UL: 35, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 8, UL: 35, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 8, UL: 35, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 9, UL: 35, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 9, UL: 35, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var ZincData = &entity.NutrientData{
	Name: "锌",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 3.2, UL: 9, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 4.6, UL: 13, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 5.6, UL: 18, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 5.6, UL: 18, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 5.9, UL: 23, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 5.9, UL: 23, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 5.9, UL: 23, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 5.9, UL: 23, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 6.5, UL: 28, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 6.5, UL: 28, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var IodineData = &entity.NutrientData{
	Name: "碘",
	Unit: "ug/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 0, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 200, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 65, UL: 300, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 65, UL: 300, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 75, UL: 300, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var VitaminAData = &entity.NutrientData{
	Name: "维生素A",
	Unit: "ugRAE/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 250, UL: 700, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 280, UL: 1000, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 280, UL: 1000, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 280, UL: 1000, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 280, UL: 1000, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 320, UL: 1300, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 320, UL: 1300, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 370, UL: 1500, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 370, UL: 1500, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 410, UL: 1800, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 410, UL: 1800, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 410, UL: 1800, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 410, UL: 1800, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 450, UL: 2000, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 450, UL: 2000, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var VitaminCData = &entity.NutrientData{
	Name: "维生素C",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 35, UL: 400, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 40, UL: 600, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 40, UL: 600, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 40, UL: 600, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 40, UL: 600, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 45, UL: 600, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 45, UL: 600, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 50, UL: 900, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 50, UL: 900, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 55, UL: 900, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 55, UL: 900, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 55, UL: 900, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 55, UL: 900, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 60, UL: 1200, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 60, UL: 1200, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var VitaminEData = &entity.NutrientData{
	Name: "维生素E",
	Unit: "mgα-TE/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 150, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 200, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 200, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 200, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 200, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 250, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 250, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 300, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 300, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 300, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 300, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 350, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 350, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 0, UL: 350, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 0, UL: 350, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var VitaminB1Data = &entity.NutrientData{
	Name: "维生素B1",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 0.5, UL: 0, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 0.8, UL: 0, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 0.8, UL: 0, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 0.9, UL: 0, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 0.9, UL: 0, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 1.1, UL: 0, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 1.1, UL: 0, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var VitaminB2Data = &entity.NutrientData{
	Name: "维生素B2",
	Unit: "mg/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 0.6, UL: 0, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 0.7, UL: 0, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 0.8, UL: 0, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 0.8, UL: 0, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 0.9, UL: 0, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 0.9, UL: 0, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 1.0, UL: 0, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 1.1, UL: 0, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 1.1, UL: 0, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var FolateData = &entity.NutrientData{
	Name: "叶酸",
	Unit: "ugDFE/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 130, UL: 300, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 160, UL: 400, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 160, UL: 400, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 160, UL: 400, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 160, UL: 400, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 180, UL: 500, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 180, UL: 500, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 200, UL: 600, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 200, UL: 600, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 220, UL: 700, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 220, UL: 700, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 220, UL: 700, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 220, UL: 700, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 240, UL: 800, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 240, UL: 800, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

var NiacinData = &entity.NutrientData{
	Name: "尼克酸",
	Unit: "mgNE/d",
	AgeData: map[int]*entity.AgeNutrientData{
		1: {
			Male:   &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
			Female: &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 800, 2: 900, 3: 1000}},
		},
		2: {
			Male:   &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 1000, 2: 1100, 3: 1200}},
			Female: &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 900, 2: 1000, 3: 1100}},
		},
		3: {
			Male:   &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 1100, 2: 1200, 3: 1300}},
			Female: &entity.GenderNutrientData{EAR: 5, UL: 11, EER: map[int]float64{1: 1000, 2: 1200, 3: 1300}},
		},
		4: {
			Male:   &entity.GenderNutrientData{EAR: 6, UL: 15, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
			Female: &entity.GenderNutrientData{EAR: 6, UL: 15, EER: map[int]float64{1: 1100, 2: 1250, 3: 1400}},
		},
		5: {
			Male:   &entity.GenderNutrientData{EAR: 6, UL: 15, EER: map[int]float64{1: 1200, 2: 1400, 3: 1550}},
			Female: &entity.GenderNutrientData{EAR: 6, UL: 15, EER: map[int]float64{1: 1150, 2: 1300, 3: 1450}},
		},
		6: {
			Male:   &entity.GenderNutrientData{EAR: 7, UL: 20, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
			Female: &entity.GenderNutrientData{EAR: 7, UL: 20, EER: map[int]float64{1: 1200, 2: 1400, 3: 1600}},
		},
		7: {
			Male:   &entity.GenderNutrientData{EAR: 8, UL: 25, EER: map[int]float64{1: 1400, 2: 1600, 3: 1800}},
			Female: &entity.GenderNutrientData{EAR: 8, UL: 25, EER: map[int]float64{1: 1300, 2: 1500, 3: 1700}},
		},
		8: {
			Male:   &entity.GenderNutrientData{EAR: 9, UL: 30, EER: map[int]float64{1: 1500, 2: 1750, 3: 2000}},
			Female: &entity.GenderNutrientData{EAR: 9, UL: 30, EER: map[int]float64{1: 1400, 2: 1600, 3: 1850}},
		},
		9: {
			Male:   &entity.GenderNutrientData{EAR: 9, UL: 30, EER: map[int]float64{1: 1600, 2: 1850, 3: 2100}},
			Female: &entity.GenderNutrientData{EAR: 9, UL: 30, EER: map[int]float64{1: 1500, 2: 1700, 3: 1950}},
		},
		10: {
			Male:   &entity.GenderNutrientData{EAR: 10, UL: 35, EER: map[int]float64{1: 1700, 2: 1950, 3: 2200}},
			Female: &entity.GenderNutrientData{EAR: 10, UL: 35, EER: map[int]float64{1: 1550, 2: 1800, 3: 2050}},
		},
	},
}

func GetAllNutrientData() []*entity.NutrientData {
	return []*entity.NutrientData{
		CalciumData,
		IronData,
		ZincData,
		IodineData,
		VitaminAData,
		VitaminCData,
		VitaminEData,
		VitaminB1Data,
		VitaminB2Data,
		FolateData,
		NiacinData,
	}
}
