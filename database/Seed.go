package database

import "beshkitob_no1/models"

func SeedAdminData() {

	var standartLogin = "admin"
	var admin models.Admin

	err := DB.Where("login = ?", standartLogin).First(&admin).Error
	if err != nil {

		admin.Login = standartLogin
		admin.Password = standartLogin

		DB.Create(&admin)
	}
}
