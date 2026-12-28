package seeders

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/numeric"

	"app/models"
)

func productPrice(value float64) *float64 {
	return &value
}

type seedProduct struct {
	Sequence      int
	LegacySKU     string
	Name          string
	Description   string
	Kind          models.ProductKind
	Category      models.ProductCategory
	Unit          models.ProductUnit
	PurchasePrice *float64
	SalePrice     *float64
	TaxType       models.TaxType
	TaxRate       int
	TrackStock    bool
	CurrentStock  int64
	MinimumStock  int64
}

var (
	skuVacunaAntirrabica          = productSKU(1)
	skuVacunaPolivalente          = productSKU(2)
	skuDesparasitanteCanino       = productSKU(3)
	skuAmoxicilina                = productSKU(4)
	skuMeloxicam                  = productSKU(5)
	skuAlimentoAdulto15           = productSKU(6)
	skuAlimentoCachorro10         = productSKU(7)
	skuAlimentoGato7              = productSKU(8)
	skuArenaGato10                = productSKU(9)
	skuShampooAntipulgas          = productSKU(10)
	skuCollarAntipulgas           = productSKU(11)
	skuJugueteMordedor            = productSKU(12)
	skuCorreaArnes                = productSKU(13)
	skuJeringa5                   = productSKU(14)
	skuGasaEsteril                = productSKU(15)
	skuGuantesExamen              = productSKU(16)
	skuAlcohol500                 = productSKU(17)
	skuConsultaGeneral            = productSKU(18)
	skuConsultaEspecializada      = productSKU(19)
	skuExamenLaboratorio          = productSKU(20)
	skuFipronil                   = productSKU(25)
	skuPrazicantel                = productSKU(26)
	skuFebendazol                 = productSKU(27)
	skuMetronidazol               = productSKU(29)
	skuDoxiciclina                = productSKU(31)
	skuColirio                    = productSKU(38)
	skuLimpiadorOidos             = productSKU(39)
	skuAntisepticoSpray           = productSKU(40)
	skuShampooDermatologico       = productSKU(71)
	skuAcondicionador             = productSKU(72)
	skuPerfumeMascotas            = productSKU(74)
	skuCepilloDental              = productSKU(76)
	skuJugueteGato                = productSKU(77)
	skuEsterilizacionCaninaHembra = productSKU(105)
	skuEsterilizacionCaninaMacho  = productSKU(106)
	skuEsterilizacionFelinaHembra = productSKU(107)
	skuEsterilizacionFelinaMacho  = productSKU(108)
	skuBanoTerapeutico            = productSKU(115)
	skuBanoPeluqueria             = productSKU(116)
	skuBanoMedicado               = productSKU(117)
	skuCortePeloPequeno           = productSKU(118)
	skuCortePeloGrande            = productSKU(119)
	skuPeinado                    = productSKU(120)
	skuCorteUnas                  = productSKU(121)
	skuLimpiezaOidos              = productSKU(122)
	skuTripleFelina               = productSKU(21)
	skuBordetella                 = productSKU(22)
	skuLeucemiaFelina             = productSKU(23)
	skuMoquillo                   = productSKU(24)
	skuIvermectina                = productSKU(28)
	skuEnrofloxacina              = productSKU(30)
	skuPrednisolona               = productSKU(32)
	skuOmeprazol                  = productSKU(33)
	skuSueroFisiologico           = productSKU(34)
	skuSueroGlucosado             = productSKU(35)
	skuVitaminaB                  = productSKU(36)
	skuHierro                     = productSKU(37)
	skuAlimentoSenior             = productSKU(41)
	skuAlimentoHipoalergenico     = productSKU(42)
	skuAlimentoRenal              = productSKU(43)
	skuAlimentoConejo             = productSKU(44)
	skuAlimentoAves               = productSKU(45)
	skuSnacksPerro                = productSKU(46)
	skuSnacksGato                 = productSKU(47)
	skuEspumaBano                 = productSKU(73)
	skuToallitas                  = productSKU(58)
	skuUrgencias                  = productSKU(86)
	skuConsultaFelinos            = productSKU(88)
	skuVacunacion                 = productSKU(92)
	skuDesparasitacion            = productSKU(93)
	skuMicrochip                  = productSKU(94)
	skuCuadroHematico             = productSKU(96)
	skuPerfilBioquimico           = productSKU(97)
	skuEcografia                  = productSKU(101)
	skuRadiografia                = productSKU(102)
	skuLimpiezaDental             = productSKU(110)
	skuHospitalizacionDia         = productSKU(113)
	skuGuarderia                  = productSKU(123)
	skuAdiestramiento             = productSKU(124)
	skuCremacion                  = productSKU(125)
)

func gravadoProduct(
	sequence int,
	legacy string,
	name, description string,
	category models.ProductCategory,
	unit models.ProductUnit,
	purchase, sale float64,
	stock, minimum int64,
) seedProduct {
	return seedProduct{
		Sequence: sequence, LegacySKU: legacy, Name: name, Description: description,
		Kind: models.ProductKindProducto, Category: category, Unit: unit,
		PurchasePrice: productPrice(purchase), SalePrice: productPrice(sale),
		TaxType: models.TaxGravado, TaxRate: 19, TrackStock: true,
		CurrentStock: stock, MinimumStock: minimum,
	}
}

func exentoProduct(
	sequence int,
	legacy string,
	name, description string,
	category models.ProductCategory,
	unit models.ProductUnit,
	purchase, sale float64,
	stock, minimum int64,
) seedProduct {
	product := gravadoProduct(sequence, legacy, name, description, category, unit, purchase, sale, stock, minimum)
	product.TaxType = models.TaxExento
	product.TaxRate = 0
	return product
}

func service(sequence int, legacy, name, description string, category models.ProductCategory, sale float64) seedProduct {
	return seedProduct{
		Sequence: sequence, LegacySKU: legacy, Name: name, Description: description,
		Kind: models.ProductKindServicio, Category: category, Unit: models.ProductUnitSesion,
		SalePrice: productPrice(sale), TaxType: models.TaxExento, TaxRate: 0,
		TrackStock: false,
	}
}

func productCatalog() []seedProduct {
	base := []seedProduct{
		exentoProduct(1, "VAC-ANTIRRABICA", "VACUNA ANTIRRABICA", "VACUNA ANTIRRABICA CANINA Y FELINA", models.ProductCategoryMedicamento, models.ProductUnitDosis, 18000, 25000, 10, 3),
		exentoProduct(2, "VAC-POLIVALENTE", "VACUNA POLIVALENTE CANINA", "VACUNA POLIVALENTE PARA PERROS", models.ProductCategoryMedicamento, models.ProductUnitDosis, 22000, 30000, 8, 3),
		gravadoProduct(3, "DESP-CANINO", "DESPARASITANTE CANINO", "DESPARASITANTE INTERNO PARA PERROS", models.ProductCategoryMedicamento, models.ProductUnitUnidad, 8000, 12000, 20, 5),
		gravadoProduct(4, "AMOXICILINA", "AMOXICILINA 250 MG", "ANTIBIOTICO EN FRASCO", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 25000, 38000, 1, 2),
		gravadoProduct(5, "MELOXICAM", "MELOXICAM 5 MG", "ANTIINFLAMATORIO EN FRASCO", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 18000, 28000, 4, 2),
		gravadoProduct(6, "ALIMENTO-ADULTO-15", "ALIMENTO ADULTO 15 KG", "CONCENTRADO PARA PERRO ADULTO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 95000, 125000, 12, 3),
		gravadoProduct(7, "ALIMENTO-CACHORRO-10", "ALIMENTO CACHORRO 10 KG", "CONCENTRADO PARA CACHORRO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 78000, 105000, 9, 3),
		gravadoProduct(8, "ALIMENTO-GATO-7", "ALIMENTO GATO 7.5 KG", "CONCENTRADO PARA GATO ADULTO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 82000, 110000, 7, 2),
		gravadoProduct(9, "ARENA-GATO-10", "ARENA PARA GATO 10 KG", "ARENA AGLOMERANTE", models.ProductCategoryHigiene, models.ProductUnitBolsa, 25000, 38000, 15, 4),
		gravadoProduct(10, "SHAMPOO-ANTIPULGAS", "SHAMPOO ANTIPULGAS", "SHAMPOO MEDICADO 500 ML", models.ProductCategoryHigiene, models.ProductUnitFrasco, 18000, 28000, 10, 3),
		gravadoProduct(11, "COLLAR-ANTIPULGAS", "COLLAR ANTIPULGAS", "COLLAR PREVENTIVO", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 22000, 35000, 6, 2),
		gravadoProduct(12, "JUGUETE-MORDEDOR", "JUGUETE MORDEDOR", "JUGUETE DE CAUCHO PARA PERRO", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 12000, 22000, 14, 4),
		gravadoProduct(13, "CORREA-ARNES", "CORREA CON ARNES", "ARNES AJUSTABLE PARA PERRO", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 35000, 55000, 5, 2),
		gravadoProduct(14, "JERINGA-5ML", "JERINGA 5 ML", "CAJA DE JERINGAS DESECHABLES", models.ProductCategoryInsumo, models.ProductUnitCaja, 15000, 26000, 20, 5),
		gravadoProduct(15, "GASA-ESTERIL", "GASA ESTERIL", "CAJA DE GASAS ESTERILES", models.ProductCategoryInsumo, models.ProductUnitCaja, 8000, 16000, 25, 5),
		gravadoProduct(16, "GUANTES-EXAMEN", "GUANTES DE EXAMEN", "CAJA DE GUANTES DESECHABLES", models.ProductCategoryInsumo, models.ProductUnitCaja, 20000, 32000, 18, 5),
		gravadoProduct(17, "ALCOHOL-500", "ALCOHOL 500 ML", "ALCOHOL ANTISEPTICO", models.ProductCategoryInsumo, models.ProductUnitFrasco, 6000, 12000, 30, 10),

		service(18, "CONSULTA-GENERAL", "CONSULTA GENERAL", "CONSULTA MEDICA GENERAL", models.ProductCategoryConsulta, 50000),
		service(19, "CONSULTA-ESPECIALIZADA", "CONSULTA ESPECIALIZADA", "CONSULTA CON ESPECIALISTA", models.ProductCategoryConsulta, 80000),
		service(20, "EXAMEN-LABORATORIO", "EXAMEN DE LABORATORIO", "TOMA DE MUESTRA Y ANALISIS", models.ProductCategoryExamen, 60000),

		exentoProduct(21, "", "VACUNA TRIPLE FELINA", "VACUNA TRIPLE FELINA", models.ProductCategoryMedicamento, models.ProductUnitDosis, 24000, 36000, 55, 8),
		exentoProduct(22, "", "VACUNA BORDETELLA", "VACUNA CONTRA BORDETELLA", models.ProductCategoryMedicamento, models.ProductUnitDosis, 19000, 29000, 45, 6),
		exentoProduct(23, "", "VACUNA LEUCEMIA FELINA", "VACUNA CONTRA LEUCEMIA FELINA", models.ProductCategoryMedicamento, models.ProductUnitDosis, 26000, 38000, 42, 6),
		exentoProduct(24, "", "VACUNA MOQUILLO", "VACUNA CONTRA MOQUILLO", models.ProductCategoryMedicamento, models.ProductUnitDosis, 21000, 32000, 40, 6),
		gravadoProduct(25, "", "FIPRONIL PIPETA", "ANTIPARASITARIO EXTERNO EN PIPETA", models.ProductCategoryMedicamento, models.ProductUnitUnidad, 18000, 28000, 80, 10),
		gravadoProduct(26, "", "PRAZICANTEL 50 MG", "ANTIPARASITARIO ORAL", models.ProductCategoryMedicamento, models.ProductUnitUnidad, 12000, 20000, 80, 10),
		gravadoProduct(27, "", "FEBENDAZOL 500 MG", "DESPARASITANTE ORAL EN FRASCO", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 14000, 24000, 70, 10),
		gravadoProduct(28, "", "IVERMECTINA 1%", "ANTIPARASITARIO INYECTABLE", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 16000, 26000, 60, 8),
		gravadoProduct(29, "", "METRONIDAZOL 500 MG", "ANTIBIOTICO ANTIPROTOZOARIO", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 17000, 27000, 70, 8),
		gravadoProduct(30, "", "ENROFLOXACINA 5%", "ANTIBIOTICO INYECTABLE", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 20000, 32000, 60, 8),
		gravadoProduct(31, "", "DOXICICLINA 100 MG", "ANTIBIOTICO ORAL", models.ProductCategoryMedicamento, models.ProductUnitUnidad, 9000, 16000, 75, 10),
		gravadoProduct(32, "", "PREDNISOLONA 20 MG", "ANTIINFLAMATORIO CORTICOIDE", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 15000, 25000, 55, 8),
		gravadoProduct(33, "", "OMEPRAZOL 20 MG", "PROTECTOR GASTRICO", models.ProductCategoryMedicamento, models.ProductUnitCaja, 18000, 29000, 60, 8),
		gravadoProduct(34, "", "SUERO FISIOLOGICO 500 ML", "SOLUCION SALINA ESTERIL", models.ProductCategoryInsumo, models.ProductUnitFrasco, 8000, 15000, 85, 12),
		gravadoProduct(35, "", "SUERO GLUCOSADO 500 ML", "SOLUCION GLUCOSADA ESTERIL", models.ProductCategoryInsumo, models.ProductUnitFrasco, 9000, 16000, 80, 12),
		gravadoProduct(36, "", "VITAMINA B COMPLEJO INYECTABLE", "COMPLEJO VITAMINICO INYECTABLE", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 16000, 27000, 55, 8),
		gravadoProduct(37, "", "HIERRO INYECTABLE", "SUPLEMENTO DE HIERRO INYECTABLE", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 17000, 28000, 50, 8),
		gravadoProduct(38, "", "COLIRIO OFTALMOLOGICO VETERINARIO", "SOLUCION OFTALMICA ANTIBACTERIANA", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 19000, 30000, 70, 8),
		gravadoProduct(39, "", "LIMPIADOR DE OIDOS 120 ML", "SOLUCION DE LIMPIEZA AURICULAR", models.ProductCategoryHigiene, models.ProductUnitFrasco, 15000, 24000, 70, 8),
		gravadoProduct(40, "", "ANTISEPTICO SPRAY CICATRIZANTE", "SPRAY ANTISEPTICO PARA HERIDAS", models.ProductCategoryMedicamento, models.ProductUnitFrasco, 18000, 28000, 70, 8),
		gravadoProduct(41, "", "ALIMENTO PERRO SENIOR 12 KG", "CONCENTRADO PARA PERRO MAYOR", models.ProductCategoryAlimento, models.ProductUnitBolsa, 92000, 128000, 32, 6),
		gravadoProduct(42, "", "ALIMENTO PERRO HIPOALERGENICO 10 KG", "CONCENTRADO HIPOALERGENICO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 118000, 159000, 28, 6),
		gravadoProduct(43, "", "ALIMENTO GATO RENAL 3 KG", "CONCENTRADO RENAL PARA GATO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 86000, 119000, 27, 6),
		gravadoProduct(44, "", "ALIMENTO CONEJO 2 KG", "CONCENTRADO PARA CONEJOS", models.ProductCategoryAlimento, models.ProductUnitBolsa, 24000, 38000, 35, 8),
		gravadoProduct(45, "", "ALIMENTO AVES 1 KG", "MEZCLA DE GRANOS PARA AVES", models.ProductCategoryAlimento, models.ProductUnitBolsa, 14000, 23000, 38, 8),
		gravadoProduct(46, "", "SNACKS ENTRENAMIENTO PERRO 500 G", "PREMIOS PARA ENTRENAMIENTO", models.ProductCategoryAlimento, models.ProductUnitBolsa, 16000, 27000, 70, 10),
		gravadoProduct(47, "", "SNACKS GATOS 80 G", "GALLETAS PARA GATOS", models.ProductCategoryAlimento, models.ProductUnitUnidad, 7000, 13000, 90, 12),
		gravadoProduct(48, "", "CAMA ANTIESTRES PARA MASCOTA", "CAMA REDONDA SUAVE", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 55000, 85000, 22, 4),
		gravadoProduct(49, "", "TRANSPORTADORA PERRO MEDIANO", "GUACAL PLASTICO CON REJILLA", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 120000, 175000, 18, 3),
		gravadoProduct(50, "", "ARENERO CERRADO PARA GATO", "ARENERO CON FILTRO Y PALA", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 68000, 98000, 20, 4),
		gravadoProduct(51, "", "COMEDERO DOBLE ANTIDESLIZANTE", "COMEDERO Y BEBEDERO DOBLE", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 22000, 36000, 44, 8),
		gravadoProduct(52, "", "BEBEDERO AUTOMATICO 2 L", "BEBEDERO AUTOMATICO DE GRAVEDAD", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 32000, 51000, 26, 5),
		gravadoProduct(53, "", "CEPILLO REMOVEDOR DE PELO", "CEPILLO DESLANADOR", models.ProductCategoryHigiene, models.ProductUnitUnidad, 18000, 30000, 38, 6),
		gravadoProduct(54, "", "CORTAUÑAS PROFESIONAL", "CORTAUÑAS METALICO PARA MASCOTAS", models.ProductCategoryHigiene, models.ProductUnitUnidad, 16000, 27000, 42, 6),
		gravadoProduct(55, "", "TIJERA DE PELUQUERIA", "TIJERA PROFESIONAL PUNTA REDONDA", models.ProductCategoryHigiene, models.ProductUnitUnidad, 28000, 45000, 24, 5),
		gravadoProduct(56, "", "MAQUINA DE CORTE DE PELO", "MAQUINA ELECTRICA RECARGABLE", models.ProductCategoryHigiene, models.ProductUnitUnidad, 115000, 165000, 12, 3),
		gravadoProduct(57, "", "PAÑALES PARA PERRO TALLA M", "PAÑALES DESECHABLES PARA MACHO", models.ProductCategoryHigiene, models.ProductUnitBolsa, 26000, 40000, 34, 6),
		gravadoProduct(58, "", "TOALLITAS HIPOALERGENICAS X 80", "TOALLITAS HUMEDAS SIN ALCOHOL", models.ProductCategoryHigiene, models.ProductUnitBolsa, 14000, 23000, 60, 10),
		gravadoProduct(59, "", "LIMPIADOR ENZIMATICO DE MANCHAS", "LIMPIADOR PARA ORINA Y MANCHAS", models.ProductCategoryHigiene, models.ProductUnitFrasco, 21000, 33000, 46, 8),
		gravadoProduct(60, "", "PLACAS DE IDENTIFICACION PERSONALIZADAS", "PLACA METALICA GRABADA", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 9000, 17000, 55, 10),
		gravadoProduct(61, "", "MICROCHIPS REGISTRABLES", "MICROCHIP ISO 11784 PARA MASCOTAS", models.ProductCategoryOtro, models.ProductUnitUnidad, 28000, 46000, 40, 8),
		gravadoProduct(62, "", "BOLSAS BIODEGRADABLES PARA DESECHOS", "ROLLO DE BOLSAS PARA HECES", models.ProductCategoryHigiene, models.ProductUnitUnidad, 4000, 8000, 80, 15),
		gravadoProduct(63, "", "VENDA ELASTICA 10 CM", "VENDA ELASTICA DE ALGODON", models.ProductCategoryInsumo, models.ProductUnitUnidad, 9000, 16000, 60, 10),
		gravadoProduct(64, "", "CATETER ENDOVENOSO 20G", "CAJA DE CATETERES INTRAVENOSOS", models.ProductCategoryInsumo, models.ProductUnitCaja, 32000, 49000, 35, 6),
		gravadoProduct(65, "", "SUTURA ABSORBIBLE 3-0", "HILO QUIRURGICO ESTERIL", models.ProductCategoryInsumo, models.ProductUnitUnidad, 16000, 27000, 42, 8),
		gravadoProduct(66, "", "AGUJAS HIPODERMICAS 21G", "CAJA DE AGUJAS ESTERILES", models.ProductCategoryInsumo, models.ProductUnitCaja, 12000, 21000, 70, 12),
		gravadoProduct(67, "", "ALGODON 100 G", "ALGODON HIDROFILO", models.ProductCategoryInsumo, models.ProductUnitBolsa, 6000, 11000, 90, 15),
		gravadoProduct(68, "", "LUBRICANTE PARA SONDAJE", "GEL LUBRICANTE ESTERIL", models.ProductCategoryInsumo, models.ProductUnitFrasco, 12000, 20000, 3, 6),
		gravadoProduct(69, "", "DESINFECTANTE CONCENTRADO 1 L", "DESINFECTANTE DE SUPERFICIES", models.ProductCategoryInsumo, models.ProductUnitFrasco, 14000, 23000, 42, 8),
		gravadoProduct(70, "", "CLORHEXIDINA SOLUCION 500 ML", "ANTISEPTICO PARA PIEL", models.ProductCategoryInsumo, models.ProductUnitFrasco, 15000, 24000, 58, 10),
		gravadoProduct(71, "", "SHAMPOO MEDICADO DERMATOLOGICO", "SHAMPOO TERAPEUTICO PARA PIEL", models.ProductCategoryHigiene, models.ProductUnitFrasco, 22000, 34000, 2, 5),
		gravadoProduct(72, "", "ACONDICIONADOR DE PELO 300 ML", "ACONDICIONADOR DEMOSTRATIVO", models.ProductCategoryHigiene, models.ProductUnitFrasco, 17000, 28000, 55, 10),
		gravadoProduct(73, "", "ESPUMA DE BAÑO EN SECO", "ESPUMA LIMPIADORA SIN ENJUAGUE", models.ProductCategoryHigiene, models.ProductUnitFrasco, 20000, 32000, 40, 8),
		gravadoProduct(74, "", "PERFUME PARA MASCOTAS 100 ML", "COLONIA SUAVE PARA MASCOTAS", models.ProductCategoryHigiene, models.ProductUnitFrasco, 15000, 26000, 60, 10),
		gravadoProduct(75, "", "PROTECTOR SOLAR PARA MASCOTAS", "CREMA PROTECTORA FACTOR 30", models.ProductCategoryHigiene, models.ProductUnitFrasco, 24000, 37000, 34, 6),
		gravadoProduct(76, "", "CEPILLO DENTAL Y CREMA DENTAL", "KIT DE HIGIENE ORAL", models.ProductCategoryHigiene, models.ProductUnitUnidad, 13000, 22000, 48, 8),
		gravadoProduct(77, "", "JUGUETE INTERACTIVO PARA GATO", "JUGUETE CON PLUMAS Y CASCABEL", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 11000, 19000, 60, 10),
		gravadoProduct(78, "", "RASQUETA PARA GATOS", "RASQUETA DE CARTON CORRUGADO", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 18000, 30000, 38, 6),
		gravadoProduct(79, "", "CASA PARA GATO", "CASA DE TELA PLEGABLE", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 65000, 96000, 16, 3),
		gravadoProduct(80, "", "FUENTE DE AGUA PARA GATOS", "FUENTE AUTOMATICA CON FILTRO", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 85000, 125000, 18, 4),
		gravadoProduct(81, "", "ARNES PARACAIDAS", "ARNES PARA PASEOS SEGUROS", models.ProductCategoryAccesorio, models.ProductUnitUnidad, 28000, 45000, 32, 6),
		gravadoProduct(82, "", "IDENTIFICADOR GPS PARA MASCOTAS", "LOCALIZADOR GPS RECARGABLE", models.ProductCategoryOtro, models.ProductUnitUnidad, 145000, 210000, 2, 4),
		gravadoProduct(83, "", "BOTIQUIN VETERINARIO BASICO", "KIT DE PRIMEROS AUXILIOS", models.ProductCategoryOtro, models.ProductUnitUnidad, 48000, 75000, 20, 4),
		gravadoProduct(84, "", "TERMOMETRO DIGITAL VETERINARIO", "TERMOMETRO DIGITAL FLEXIBLE", models.ProductCategoryOtro, models.ProductUnitUnidad, 26000, 42000, 26, 5),
		gravadoProduct(85, "", "ESTETOSCOPIO VETERINARIO", "ESTETOSCOPIO DE DOBLE CAMPANA", models.ProductCategoryOtro, models.ProductUnitUnidad, 58000, 89000, 14, 3),

		service(86, "", "CONSULTA DE URGENCIAS", "ATENCION INMEDIATA DE URGENCIAS", models.ProductCategoryConsulta, 95000),
		service(87, "", "CONSULTA A DOMICILIO", "ATENCION VETERINARIA EN CASA", models.ProductCategoryConsulta, 120000),
		service(88, "", "CONSULTA PARA FELINOS", "ATENCION ESPECIALIZADA EN GATOS", models.ProductCategoryConsulta, 75000),
		service(89, "", "CONSULTA PARA EXOTICOS", "ATENCION DE AVES REPTILES Y ROEDORES", models.ProductCategoryConsulta, 90000),
		service(90, "", "CONSULTA DERMATOLOGICA", "EVALUACION DE PIEL Y PELO", models.ProductCategoryConsulta, 85000),
		service(91, "", "CONSULTA CARDIOLOGICA", "EVALUACION CARDIOVASCULAR", models.ProductCategoryConsulta, 110000),
		service(92, "", "VACUNACION", "APLICACION DE VACUNA EN CONSULTORIO", models.ProductCategoryProcedimiento, 25000),
		service(93, "", "DESPARASITACION", "ADMINISTRACION DE DESPARASITANTE", models.ProductCategoryProcedimiento, 20000),
		service(94, "", "IMPLANTACION DE MICROCHIP", "IMPLANTE Y REGISTRO DE MICROCHIP", models.ProductCategoryProcedimiento, 60000),
		service(95, "", "TOMA DE MUESTRA SANGUINEA", "VENOPUNCION POR TECNICO", models.ProductCategoryExamen, 30000),
		service(96, "", "CUADRO HEMATICO", "ANALISIS DE SANGRE COMPLETO", models.ProductCategoryExamen, 55000),
		service(97, "", "PERFIL BIOQUIMICO COMPLETO", "ANALISIS DE ORGANOS Y ELECTROLITOS", models.ProductCategoryExamen, 135000),
		service(98, "", "COPROLOGICO", "ANALISIS DE MATERIA FECAL", models.ProductCategoryExamen, 40000),
		service(99, "", "PRUEBA RAPIDA DE PARVOVIRUS", "PRUEBA INMUNOCROMATOGRAFICA", models.ProductCategoryExamen, 45000),
		service(100, "", "PRUEBA RAPIDA DE LEUCEMIA FELINA", "PRUEBA RAPIDA VIRAL", models.ProductCategoryExamen, 52000),
		service(101, "", "ECOGRAFIA ABDOMINAL", "ECOGRAFIA CON SEDACION LIGERA", models.ProductCategoryExamen, 140000),
		service(102, "", "RADIOGRAFIA DIGITAL", "RADIOGRAFIA POR REGION", models.ProductCategoryExamen, 85000),
		service(103, "", "CITOLOGIA", "TOMA Y LECTURA DE MUESTRA CELULAR", models.ProductCategoryExamen, 70000),
		service(104, "", "CULTIVO Y ANTIBIOGRAMA", "CULTIVO MICROBIOLOGICO", models.ProductCategoryExamen, 125000),
		service(105, "", "ESTERILIZACION CANINA HEMBRA", "OVARIOHISTERECTOMIA CANINA", models.ProductCategoryProcedimiento, 520000),
		service(106, "", "ESTERILIZACION CANINA MACHO", "ORQUIECTOMIA CANINA", models.ProductCategoryProcedimiento, 280000),
		service(107, "", "ESTERILIZACION FELINA HEMBRA", "OVARIOHISTERECTOMIA FELINA", models.ProductCategoryProcedimiento, 380000),
		service(108, "", "ESTERILIZACION FELINA MACHO", "ORQUIECTOMIA FELINA", models.ProductCategoryProcedimiento, 190000),
		service(109, "", "CIRUGIA DE TEJIDOS BLANDOS", "PROCEDIMIENTO QUIRURGICO GENERAL", models.ProductCategoryProcedimiento, 650000),
		service(110, "", "LIMPIEZA DENTAL ULTRASONICA", "PROFILAXIS DENTAL COMPLETA", models.ProductCategoryProcedimiento, 240000),
		service(111, "", "EXTRACCION DENTAL", "EXTRACCION DE PIEZA DENTAL", models.ProductCategoryProcedimiento, 180000),
		service(112, "", "SUTURA DE HERIDA", "LIMPIEZA Y SUTURA DE HERIDA", models.ProductCategoryProcedimiento, 160000),
		service(113, "", "HOSPITALIZACION DIA", "OBSERVACION Y CUIDADOS POR DIA", models.ProductCategoryProcedimiento, 140000),
		service(114, "", "HOSPITALIZACION 24 HORAS", "CUIDADOS INTENSIVOS POR DIA", models.ProductCategoryProcedimiento, 260000),
		service(115, "", "BAÑO TERAPEUTICO", "BAÑO MEDICADO CON SECADO", models.ProductCategoryOtroServicio, 70000),
		service(116, "", "BAÑO Y PELUQUERIA COMPLETA", "BAÑO CORTE Y SECADO", models.ProductCategoryOtroServicio, 95000),
		service(117, "", "BAÑO MEDICADO ANTIPULGAS", "BAÑO CON TRATAMIENTO ANTIPARASITARIO", models.ProductCategoryOtroServicio, 75000),
		service(118, "", "CORTE DE PELO RAZA PEQUEÑA", "PELUQUERIA PARA RAZAS PEQUEÑAS", models.ProductCategoryOtroServicio, 60000),
		service(119, "", "CORTE DE PELO RAZA GRANDE", "PELUQUERIA PARA RAZAS GRANDES", models.ProductCategoryOtroServicio, 90000),
		service(120, "", "PEINADO Y CEPILLADO", "SESION DE CEPILLADO Y DESLANADO", models.ProductCategoryOtroServicio, 35000),
		service(121, "", "CORTE DE UÑAS", "CORTE Y LIMADO DE UÑAS", models.ProductCategoryOtroServicio, 18000),
		service(122, "", "LIMPIEZA DE OIDOS", "LIMPIEZA AURICULAR BASICA", models.ProductCategoryOtroServicio, 22000),
		service(123, "", "GUARDERIA POR DIA", "CUIDADO POR JORNADA COMPLETA", models.ProductCategoryOtroServicio, 45000),
		service(124, "", "ADIESTRAMIENTO BASICO X 10 SESIONES", "PAQUETE DE OBEDIENCIA BASICA", models.ProductCategoryOtroServicio, 450000),
		service(125, "", "CREMACION DE MASCOTA", "SERVICIO DE CREMACION ACOMPAÑADA", models.ProductCategoryOtroServicio, 320000),
	}
	return append(base, extraProductCatalog()...)
}

func migrateLegacyProductSKU(ctx context.Context, legacy, newSKU string) error {
	if legacy == "" || legacy == newSKU {
		return nil
	}
	exists, err := model.Query[models.Product]().WhereEq("sku", legacy).Exists(ctx)
	if err != nil || !exists {
		return err
	}
	newExists, err := model.Query[models.Product]().WhereEq("sku", newSKU).Exists(ctx)
	if err != nil || newExists {
		return err
	}
	product, err := model.Query[models.Product]().WhereEq("sku", legacy).First(ctx)
	if err != nil {
		return err
	}
	return model.Update(ctx, &product, db.Values{"sku": newSKU})
}

// products deja un catalogo completo de productos y servicios veterinarios.
// Se puede correr varias veces porque busca por SKU y migra los codigos antiguos a EAN-13.
func products(ctx context.Context) error {
	for _, item := range productCatalog() {
		sku := productSKU(item.Sequence)
		if err := migrateLegacyProductSKU(ctx, item.LegacySKU, sku); err != nil {
			return err
		}

		description := item.Description
		_, _, err := model.FirstOrCreate[models.Product](ctx, db.Values{
			"sku": sku,
		}, db.Values{
			"name":           item.Name,
			"description":    &description,
			"kind":           item.Kind,
			"category":       item.Category,
			"unit":           item.Unit,
			"purchase_price": item.PurchasePrice,
			"sale_price":     item.SalePrice,
			"tax_type":       item.TaxType,
			"tax_rate":       item.TaxRate,
			"track_stock":    item.TrackStock,
			"current_stock":  numeric.FromInt(item.CurrentStock),
			"minimum_stock":  numeric.FromInt(item.MinimumStock),
			"is_active":      true,
		})
		if err != nil {
			return err
		}
	}

	return nil
}
