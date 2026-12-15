package seeders

import (
	laravel "go.laravel.com"
)

var All = []laravel.Seeder{
	{Name: "users", Run: users},
	{Name: "municipalities", Run: municipalities},
	{Name: "third_parties", Run: thirdParties},
	{Name: "pets", Run: pets},
	{Name: "veterinarians", Run: veterinarians},
	{Name: "appointments", Run: appointments},
	{Name: "products", Run: products},
	{Name: "settings", Run: settings},
	{Name: "consultations", Run: consultations},
	{Name: "preventive_treatments", Run: preventiveTreatments},
	{Name: "medical_history", Run: medicalHistory},
	{Name: "sales", Run: sales},
}
