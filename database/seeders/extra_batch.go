package seeders

import (
	"time"

	"go.laravel.com/date"

	"app/models"
)

func extraBatchUsers() []seedUser {
	return []seedUser{
		{Name: "ANDREA MORALES", Email: "andrea.morales@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "SEBASTIAN ROJAS", Email: "sebastian.rojas@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "VALERIA CASTILLO", Email: "valeria.castillo@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "MARTIN SALAZAR", Email: "martin.salazar@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "SOFIA HERRERA", Email: "sofia.herrera@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "JUAN DAVID PENA", Email: "juandavid.pena@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "CAROLINA GIL", Email: "carolina.gil@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "NICOLAS TORRES", Email: "nicolas.torres@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "ISABELLA MORENO", Email: "isabella.moreno@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "TOMAS HERRERA", Email: "tomas.herrera@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "JUAN JOSE RUIZ", Email: "juanjose.ruiz@gmail.com", Role: models.RolePropietario, IsActive: true},
		{Name: "MARIANA LOPEZ", Email: "mariana.lopez@gmail.com", Role: models.RolePropietario, IsActive: true},

		{Name: "DR. FELIPE ARANGO", Email: "felipe.arango@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DRA. DANIELA PINZON", Email: "daniela.pinzon@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DR. ANDRES CAMILO DIAZ", Email: "andres.diaz@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DRA. PAULA JIMENEZ", Email: "paula.jimenez@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DR. JUAN PABLO MEJIA", Email: "juanpablo.mejia@greta.com", Role: models.RoleVeterinario, IsActive: true},
		{Name: "DRA. SARA TORO", Email: "sara.toro@greta.com", Role: models.RoleVeterinario, IsActive: true},

		{Name: "RECEPCION GRETA", Email: "recepcion@greta.com", Role: models.RoleAdmin, IsActive: true},
		{Name: "COORDINACION CLINICA", Email: "coordinacion@greta.com", Role: models.RoleAdmin, IsActive: true},
	}
}

func extraBatchVetProfiles() map[string]seedVetProfile {
	return map[string]seedVetProfile{
		"felipe.arango@greta.com":   {Card: "COMVEZCOL-24501", Specialty: "NEUROLOGIA VETERINARIA"},
		"daniela.pinzon@greta.com":  {Card: "COMVEZCOL-25117", Specialty: "ANESTESIOLOGIA VETERINARIA"},
		"andres.diaz@greta.com":     {Card: "COMVEZCOL-23844", Specialty: "TRAUMATOLOGIA VETERINARIA"},
		"paula.jimenez@greta.com":   {Card: "COMVEZCOL-26309", Specialty: "OFTALMOLOGIA VETERINARIA"},
		"juanpablo.mejia@greta.com": {Card: "COMVEZCOL-22976", Specialty: "REPRODUCCION ANIMAL"},
		"sara.toro@greta.com":       {Card: "COMVEZCOL-25880", Specialty: "MEDICINA PREVENTIVA"},
	}
}

func ownerParty(name, email, document, cellphone, cityCode, street string) seedThirdParty {
	return seedThirdParty{
		UserEmail: email, IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: document,
		Name: name, Email: seedPtr(email), Cellphone: cellphone, MunicipalityCode: cityCode, Street: street,
		OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
	}
}

func supplierParty(name, company, nit, email, cellphone, cityCode, street string) seedThirdParty {
	return seedThirdParty{
		IsSupplier: true, DocumentType: models.DocumentNIT, DocumentNumber: nit,
		DV: seedPtr(seedCheckDigit(nit)), Company: seedPtr(company), Name: name,
		Email: seedPtr(email), Cellphone: cellphone, MunicipalityCode: cityCode, Street: street,
		OrganizationType: "PERSONA JURIDICA", Tribute: "RESPONSABLE DE IVA", FiscalResponsibilities: "R-99-PJ",
	}
}

func employeeParty(name, email, document, cellphone, street string) seedThirdParty {
	return seedThirdParty{
		IsEmployee: true, DocumentType: models.DocumentCC, DocumentNumber: document,
		Name: name, Email: seedPtr(email), Cellphone: cellphone, MunicipalityCode: "41001", Street: street,
		OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
	}
}

func extraBatchThirdParties() []seedThirdParty {
	return []seedThirdParty{
		ownerParty("ANDREA MORALES", "andrea.morales@gmail.com", "1045123001", "3201112233", "11001", "CALLE 45 # 12-18"),
		ownerParty("SEBASTIAN ROJAS", "sebastian.rojas@gmail.com", "1045123002", "3212223344", "05001", "CARRERA 43 # 10-25"),
		ownerParty("VALERIA CASTILLO", "valeria.castillo@gmail.com", "1045123003", "3223334455", "76001", "AVENIDA 5 # 22-40"),
		ownerParty("MARTIN SALAZAR", "martin.salazar@gmail.com", "1045123004", "3234445566", "73001", "CALLE 15 # 8-32"),
		ownerParty("SOFIA HERRERA", "sofia.herrera@gmail.com", "1045123005", "3245556677", "50001", "CARRERA 28 # 40-11"),
		ownerParty("JUAN DAVID PENA", "juandavid.pena@gmail.com", "1045123006", "3256667788", "52001", "CALLE 18 # 25-60"),
		ownerParty("CAROLINA GIL", "carolina.gil@gmail.com", "1045123007", "3267778899", "19001", "CARRERA 9 # 6-15"),
		ownerParty("NICOLAS TORRES", "nicolas.torres@gmail.com", "1045123008", "3278889900", "25307", "CALLE 20 # 11-48"),
		ownerParty("ISABELLA MORENO", "isabella.moreno@gmail.com", "1045123009", "3289990011", "68001", "CARRERA 33 # 45-20"),
		ownerParty("TOMAS HERRERA", "tomas.herrera@gmail.com", "1045123010", "3290001122", "66001", "CALLE 12 # 17-33"),
		ownerParty("JUAN JOSE RUIZ", "juanjose.ruiz@gmail.com", "1045123011", "3301112200", "11001", "CARRERA 24 # 62-18"),
		ownerParty("MARIANA LOPEZ", "mariana.lopez@gmail.com", "1045123012", "3312223311", "41001", "CALLE 32 # 14-55"),

		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789001", Name: "CAMILO ANDRES GOMEZ", Email: seedPtr("camilo.gomez@example.com"), Cellphone: "3323334422", MunicipalityCode: "41001", Street: "CARRERA 10 # 18-22", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},
		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789002", Name: "LAURA SOFIA MENDEZ", Email: seedPtr("laura.mendez@example.com"), Cellphone: "3334445533", MunicipalityCode: "05001", Street: "CALLE 22 # 30-14", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},
		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789003", Name: "RAUL ALBERTO DIAZ", Email: seedPtr("raul.diaz@example.com"), Cellphone: "3345556644", MunicipalityCode: "76001", Street: "CARRERA 12 # 45-08", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},
		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789004", Name: "MONICA PATRICIA LEON", Email: seedPtr("monica.leon@example.com"), Cellphone: "3356667755", MunicipalityCode: "11001", Street: "CALLE 70 # 25-40", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},
		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789005", Name: "GABRIEL ANTONIO PARRA", Email: seedPtr("gabriel.parra@example.com"), Cellphone: "3367778866", MunicipalityCode: "50001", Street: "CARRERA 15 # 52-19", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},
		{IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1056789006", Name: "CLAUDIA ROCIO VEGA", Email: seedPtr("claudia.vega@example.com"), Cellphone: "3378889977", MunicipalityCode: "52001", Street: "CALLE 10 # 20-70", OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN"},

		supplierParty("NUTRICION ANIMAL DEL SUR", "NUTRICION ANIMAL DEL SUR SAS", "901555111", "pedidos@nutricionalsur.com", "6015551122", "41001", "CARRERA 20 # 12-45"),
		supplierParty("FARMACEUTICA VETCOL", "FARMACEUTICA VETCOL SAS", "900777222", "ventas@vetcol.com", "6013334455", "11001", "CALLE 90 # 15-30"),
		supplierParty("EQUIPOS VETERINARIOS ANDINOS", "EQUIPOS VETERINARIOS ANDINOS SAS", "901888333", "ventas@equiposveterinarios.com", "6044445566", "05001", "CARRERA 50 # 20-18"),
		supplierParty("AGROPECUARIA HUILA", "AGROPECUARIA HUILA SAS", "900999444", "compras@agrohuila.com", "6083334455", "41001", "CALLE 15 # 9-28"),

		employeeParty("ANDRES FELIPE CASTRO", "andres.castro@greta.com", "1020304054", "3401112233", "CARRERA 16 # 10-22"),
		employeeParty("JULIANA ANDREA RIOS", "juliana.rios@greta.com", "1020304055", "3412223344", "CALLE 28 # 18-40"),
		employeeParty("CARLOS MARIO ESPITIA", "carlos.espitia@greta.com", "1020304056", "3423334455", "CARRERA 12 # 24-16"),
		employeeParty("LUISA FERNANDA PARRA", "luisa.parra@greta.com", "1020304057", "3434445566", "CALLE 21 # 15-31"),
	}
}

func petEntry(owner, name string, species models.Species, breed string, sex models.Sex, year int, month time.Month, day int, color string, neutered bool, weight string) seedPet {
	return seedPet{
		OwnerDocument: owner, Name: name, Species: species, Breed: breed, Sex: sex,
		BirthDate: date.Date{Year: year, Month: month, Day: day}, Color: color,
		Neutered: neutered, CurrentWeightKg: weight,
	}
}

func extraBatchPets() []seedPet {
	return []seedPet{
		petEntry("1045123001", "DEXTER", models.SpeciesPerro, "BOXER", models.SexMacho, 2020, 3, 12, "ATIGRADO", true, "28.50"),
		petEntry("1045123001", "MISSA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2022, 7, 8, "TRICOLOR", true, "4.10"),
		petEntry("1045123002", "APOLO", models.SpeciesPerro, "ROTTWEILER", models.SexMacho, 2019, 11, 21, "NEGRO Y CAFE", true, "42.00"),
		petEntry("1045123002", "CLEO", models.SpeciesGato, "PERSA", models.SexHembra, 2021, 5, 17, "GRIS", true, "4.80"),
		petEntry("1045123003", "BOLT", models.SpeciesPerro, "MESTIZO", models.SexMacho, 2020, 1, 30, "BLANCO", false, "17.30"),
		petEntry("1045123003", "FIONA", models.SpeciesConejo, "CABEZA DE LEON", models.SexHembra, 2023, 4, 6, "CAFE", false, "1.70"),
		petEntry("1045123004", "RAMBO", models.SpeciesPerro, "SCHNAUZER", models.SexMacho, 2018, 9, 14, "SAL Y PIMIENTA", true, "19.20"),
		petEntry("1045123004", "LILY", models.SpeciesGato, "BENGALI", models.SexHembra, 2022, 2, 26, "ATIGRADO", true, "4.30"),
		petEntry("1045123005", "ZEUS", models.SpeciesPerro, "SAN BERNARDO", models.SexMacho, 2017, 6, 11, "BLANCO Y CAFE", true, "55.00"),
		petEntry("1045123005", "MIA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2023, 8, 19, "TRICOLOR", false, "3.70"),
		petEntry("1045123006", "OREO", models.SpeciesPerro, "CANICHE", models.SexMacho, 2021, 10, 5, "NEGRO", true, "8.40"),
		petEntry("1045123006", "BELLA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2022, 12, 12, "BLANCO", true, "4.00"),
		petEntry("1045123007", "COOPER", models.SpeciesPerro, "CORGI", models.SexMacho, 2020, 4, 23, "DORADO", true, "12.80"),
		petEntry("1045123007", "PEPA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2023, 6, 2, "NARANJA", false, "3.60"),
		petEntry("1045123008", "TITAN", models.SpeciesPerro, "BULLMASTIFF", models.SexMacho, 2019, 8, 16, "ATIGRADO", true, "48.00"),
		petEntry("1045123008", "MORA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2022, 9, 27, "NEGRO", true, "4.20"),
		petEntry("1045123009", "NEGRO", models.SpeciesPerro, "CRIOLLO", models.SexMacho, 2020, 11, 9, "NEGRO", false, "21.50"),
		petEntry("1045123009", "CHISPA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2021, 7, 30, "NARANJA", true, "3.90"),
		petEntry("1045123010", "PIPO", models.SpeciesPerro, "BEAGLE", models.SexMacho, 2021, 3, 3, "TRICOLOR", true, "10.90"),
		petEntry("1045123010", "DONA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2022, 5, 14, "GRIS", false, "4.30"),
		petEntry("1045123011", "BOSCO", models.SpeciesPerro, "PASTOR BELGA", models.SexMacho, 2019, 1, 25, "CAFE", true, "29.00"),
		petEntry("1045123011", "AZABACHE", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2023, 3, 18, "NEGRO", true, "3.80"),
		petEntry("1045123012", "PASCUAL", models.SpeciesPerro, "MESTIZO", models.SexMacho, 2022, 10, 7, "BLANCO Y CAFE", false, "15.60"),
		petEntry("1045123012", "PIMIENTA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2021, 4, 29, "GRIS", true, "4.10"),
		petEntry("1056789001", "MATEO", models.SpeciesPerro, "LABRADOR", models.SexMacho, 2020, 6, 15, "NEGRO", true, "30.20"),
		petEntry("1056789002", "NIEVE", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2022, 12, 1, "BLANCO", false, "3.50"),
		petEntry("1056789003", "PIRATA", models.SpeciesPerro, "CRIOLLO", models.SexMacho, 2021, 8, 22, "CAFE", false, "18.90"),
		petEntry("1056789004", "PICASSO", models.SpeciesPerro, "SHIH TZU", models.SexMacho, 2023, 2, 9, "BLANCO Y NEGRO", true, "6.10"),
		petEntry("1056789005", "ALBA", models.SpeciesGato, "CRIOLLO", models.SexHembra, 2021, 10, 11, "TRICOLOR", true, "4.40"),
		petEntry("1056789006", "TANGO", models.SpeciesPerro, "DOBERMAN", models.SexMacho, 2019, 5, 28, "NEGRO Y CAFE", true, "34.50"),
	}
}
