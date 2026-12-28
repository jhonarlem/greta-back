package seeders

import (
	"context"
	"fmt"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

type seedThirdParty struct {
	UserEmail              string
	IsOwner                bool
	IsSupplier             bool
	IsEmployee             bool
	DocumentType           models.DocumentType
	DocumentNumber         string
	DV                     *int
	Company                *string
	Name                   string
	Email                  *string
	Cellphone              string
	MunicipalityCode       string
	Street                 string
	OrganizationType       string
	Tribute                string
	FiscalResponsibilities string
}

func seedThirdPartyEntries() []seedThirdParty {
	base := []seedThirdParty{
		{
			UserEmail: "propietario@greta.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1020304050",
			Name: "JUAN PEREZ", Email: seedPtr("juan.perez@example.com"), Cellphone: "3001234567",
			MunicipalityCode: "41001", Street: "CALLE 10 # 5-20",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsSupplier: true, DocumentType: models.DocumentNIT, DocumentNumber: "900123456",
			DV: seedPtr(5), Company: seedPtr("DISTRIBUIDORA SUR SAS"), Name: "DISTRIBUIDORA SUR",
			Email: seedPtr("compras@distribuidorasur.com"), Cellphone: "6011234567",
			MunicipalityCode: "41001", Street: "CARRERA 45 # 12-30",
			OrganizationType: "PERSONA JURIDICA", Tribute: "RESPONSABLE DE IVA", FiscalResponsibilities: "R-99-PJ",
		},
		{
			IsEmployee: true, DocumentType: models.DocumentCC, DocumentNumber: "1020304051",
			Name: "MARIA GOMEZ", Email: seedPtr("maria.gomez@example.com"), Cellphone: "3009876543",
			MunicipalityCode: "41001", Street: "CARRERA 8 # 3-15",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "222222222222",
			Name: "CONSUMIDOR FINAL", Email: seedPtr("notiene@notiene.com"), Cellphone: "0000000000",
			MunicipalityCode: "41676", Street: "SIN DIRECCION",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO APLICA", FiscalResponsibilities: "R-99-PN",
		},

		{
			UserEmail: "laura.martinez@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456789",
			Name: "LAURA MARTINEZ", Email: seedPtr("laura.martinez@gmail.com"), Cellphone: "3104567890",
			MunicipalityCode: "11001", Street: "CARRERA 15 # 88-24",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "carlos.andrade@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456790",
			Name: "CARLOS ANDRADE", Email: seedPtr("carlos.andrade@gmail.com"), Cellphone: "3115678901",
			MunicipalityCode: "05001", Street: "CALLE 10B SUR # 25-40",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "paola.ramirez@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456791",
			Name: "PAOLA RAMIREZ", Email: seedPtr("paola.ramirez@gmail.com"), Cellphone: "3126789012",
			MunicipalityCode: "76001", Street: "AVENIDA 6N # 23-15",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "diego.castillo@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456792",
			Name: "DIEGO CASTILLO", Email: seedPtr("diego.castillo@gmail.com"), Cellphone: "3137890123",
			MunicipalityCode: "73001", Street: "CARRERA 5 # 12-08",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "natalia.gomez@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456793",
			Name: "NATALIA GOMEZ", Email: seedPtr("natalia.gomez@gmail.com"), Cellphone: "3148901234",
			MunicipalityCode: "50001", Street: "CALLE 40 # 28-33",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "jorge.vargas@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456794",
			Name: "JORGE VARGAS", Email: seedPtr("jorge.vargas@gmail.com"), Cellphone: "3159012345",
			MunicipalityCode: "52001", Street: "CARRERA 27 # 14-60",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "daniela.moreno@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456795",
			Name: "DANIELA MORENO", Email: seedPtr("daniela.moreno@gmail.com"), Cellphone: "3160123456",
			MunicipalityCode: "19001", Street: "CALLE 4 # 8-21",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "felipe.cardenas@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456796",
			Name: "FELIPE CARDENAS", Email: seedPtr("felipe.cardenas@gmail.com"), Cellphone: "3171234567",
			MunicipalityCode: "25307", Street: "CARRERA 12 # 16-45",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "marcela.suarez@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456797",
			Name: "MARCELA SUAREZ", Email: seedPtr("marcela.suarez@gmail.com"), Cellphone: "3182345678",
			MunicipalityCode: "68001", Street: "CALLE 36 # 22-10",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			UserEmail: "andres.pineda@gmail.com", IsOwner: true,
			DocumentType: models.DocumentCC, DocumentNumber: "1032456798",
			Name: "ANDRES PINEDA", Email: seedPtr("andres.pineda@gmail.com"), Cellphone: "3193456789",
			MunicipalityCode: "66001", Street: "CARRERA 8 # 19-55",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "36123456",
			Name: "GLORIA PATRICIA TORRES", Email: seedPtr("gloria.torres@example.com"), Cellphone: "3204567890",
			MunicipalityCode: "41001", Street: "CALLE 18 # 6-30",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "16543210",
			Name: "HECTOR RAMIREZ", Email: seedPtr("hector.ramirez@example.com"), Cellphone: "3215678901",
			MunicipalityCode: "41001", Street: "CARRERA 7 # 15-22",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "52987654",
			Name: "LILIANA ARIAS", Email: seedPtr("liliana.arias@example.com"), Cellphone: "3226789012",
			MunicipalityCode: "11001", Street: "CALLE 80 # 45-18",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "80321456",
			Name: "OSCAR MENDOZA", Email: seedPtr("oscar.mendoza@example.com"), Cellphone: "3237890123",
			MunicipalityCode: "50001", Street: "CARRERA 30 # 35-70",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsOwner: true, DocumentType: models.DocumentCC, DocumentNumber: "1012345678",
			Name: "CAMILO ROJAS", Email: seedPtr("camilo.rojas@example.com"), Cellphone: "3248901234",
			MunicipalityCode: "76001", Street: "CALLE 5 # 34-12",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},

		{
			IsSupplier: true, DocumentType: models.DocumentNIT, DocumentNumber: "901234567",
			DV: seedPtr(seedCheckDigit("901234567")), Company: seedPtr("VETERINARIA SUPPLY SAS"),
			Name: "VETERINARIA SUPPLY", Email: seedPtr("ventas@veterinariasupply.com"), Cellphone: "6016543210",
			MunicipalityCode: "11001", Street: "CALLE 72 # 20-35",
			OrganizationType: "PERSONA JURIDICA", Tribute: "RESPONSABLE DE IVA", FiscalResponsibilities: "R-99-PJ",
		},
		{
			IsSupplier: true, DocumentType: models.DocumentNIT, DocumentNumber: "900876543",
			DV: seedPtr(seedCheckDigit("900876543")), Company: seedPtr("LABORATORIOS BIOCARE SAS"),
			Name: "LABORATORIOS BIOCARE", Email: seedPtr("pedidos@biocare.com.co"), Cellphone: "6044443210",
			MunicipalityCode: "05001", Street: "CARRERA 43A # 18-12",
			OrganizationType: "PERSONA JURIDICA", Tribute: "RESPONSABLE DE IVA", FiscalResponsibilities: "R-99-PJ",
		},
		{
			IsSupplier: true, DocumentType: models.DocumentNIT, DocumentNumber: "901456789",
			DV: seedPtr(seedCheckDigit("901456789")), Company: seedPtr("AGROVET DEL HUILA SAS"),
			Name: "AGROVET DEL HUILA", Email: seedPtr("compras@agrovetdelhuila.com"), Cellphone: "6088765432",
			MunicipalityCode: "41001", Street: "CARRERA 5 # 8-40",
			OrganizationType: "PERSONA JURIDICA", Tribute: "RESPONSABLE DE IVA", FiscalResponsibilities: "R-99-PJ",
		},

		{
			IsEmployee: true, DocumentType: models.DocumentCC, DocumentNumber: "1020304052",
			Name: "DIANA MARCELA ROJAS", Email: seedPtr("diana.rojas@greta.com"), Cellphone: "3001112233",
			MunicipalityCode: "41001", Street: "CALLE 25 # 12-18",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
		{
			IsEmployee: true, DocumentType: models.DocumentCC, DocumentNumber: "1020304053",
			Name: "PEDRO ANTONIO SILVA", Email: seedPtr("pedro.silva@greta.com"), Cellphone: "3002223344",
			MunicipalityCode: "41001", Street: "CARRERA 18 # 9-52",
			OrganizationType: "PERSONA NATURAL", Tribute: "NO RESPONSABLE", FiscalResponsibilities: "R-99-PN",
		},
	}
	return append(base, extraBatchThirdParties()...)
}

// thirdParties deja propietarios, proveedores, empleados y consumidor final de demostracion.
// Se puede correr varias veces porque busca por numero de documento.
func thirdParties(ctx context.Context) error {
	if err := laravel.CallSeeder(ctx, "users"); err != nil {
		return err
	}
	if err := laravel.CallSeeder(ctx, "municipalities"); err != nil {
		return err
	}

	usersByEmail, err := seedUsersByEmail(ctx)
	if err != nil {
		return err
	}

	codes := []string{"41001", "41676", "11001", "05001", "76001", "73001", "50001", "52001", "19001", "25307", "68001", "66001"}
	municipalities, err := seedMunicipalitiesByCode(ctx, codes)
	if err != nil {
		return err
	}

	for _, item := range seedThirdPartyEntries() {
		municipality, ok := municipalities[item.MunicipalityCode]
		if !ok {
			return fmt.Errorf("no existe el municipio %s para el seeder de terceros", item.MunicipalityCode)
		}

		var userID *uuid.UUID
		if item.UserEmail != "" {
			user, ok := usersByEmail[item.UserEmail]
			if !ok {
				return fmt.Errorf("no existe el usuario %s para el seeder de terceros", item.UserEmail)
			}
			id := user.ID
			userID = &id
		}

		party, created, err := model.FirstOrCreate[models.ThirdParty](ctx, db.Values{
			"document_number": item.DocumentNumber,
		}, db.Values{
			"user_id":                 userID,
			"is_owner":                item.IsOwner,
			"is_supplier":             item.IsSupplier,
			"is_employee":             item.IsEmployee,
			"is_active":               true,
			"document_type":           item.DocumentType,
			"dv":                      item.DV,
			"company":                 item.Company,
			"name":                    item.Name,
			"email":                   item.Email,
			"cellphone":               item.Cellphone,
			"municipality_id":         municipality.ID,
			"street":                  item.Street,
			"organization_type":       item.OrganizationType,
			"tribute":                 item.Tribute,
			"fiscal_responsibilities": item.FiscalResponsibilities,
		})
		if err != nil {
			return err
		}

		if !created && userID != nil && (party.UserID == nil || *party.UserID != *userID) {
			if err := model.Update(ctx, &party, db.Values{"user_id": userID}); err != nil {
				return err
			}
		}
	}

	return nil
}
