package handlers

import (
	"net/http"
	"subscriptions/models"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
	"gorm.io/gorm"
)

type Repository struct {
	DB *gorm.DB
}

// @Description Модель подписки
type Sub struct {
	ServiceName string    `json:"service_name" example:"Yandex Plus"`
	Price       int       `json:"price" example:"400"`
	UserID      uuid.UUID `json:"user_id" example:"60601fee-2bf1-4721-ae6f-7636e79a0cba"`
	StartDate   string    `json:"start_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7" example:"07-2025"`
	EndDate     string    `json:"end_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7" example:"08-2025"`
}

// @Description Модель изменения подписки
type SubChange struct {
	ServiceName string `json:"service_name" example:"Yandex Plus"`
	Price       int    `json:"price" example:"400"`
	StartDate   string `json:"start_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7" example:"07-2025"`
	EndDate     string `json:"end_date" gorm:"type:varchar(7)" validate:"required,min=7,max=7" example:"08-2025"`
}

// @Description Настройка маршрутов API
func (r *Repository) SetupRoutes(app *fiber.App) {
	api := app.Group("/api")
	api.Post("/create", r.CreateSub)
	api.Get("/list", r.GetSubsList)         // list?user_id=...
	api.Get("/summary", r.GetSummaryCost)   // summary?start_date=...&end_date=...&user_id=...&service_name=...
	api.Get("/sub/:id", r.GetSubByID)       // sub id
	api.Put("/update/:id", r.ChangeSubByID) // sub id
	api.Delete("/delete/:id", r.DeleteByID) // sub id
}

// @Summary Создание новой подписки
// @Description Создание подписки
// @Tags подписки
// @Accept json
// @Produce json
// @Param subscription body Sub true "Json тело для создания подписки"
// @Success 201 {object} map[string]interface{} "Подписка успешно создана"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /create [post]
func (r *Repository) CreateSub(ctx *fiber.Ctx) error {
	sub := &Sub{}
	err := ctx.BodyParser(sub)
	if err != nil {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Ошибка разбора запроса",
		})
		return err
	}
	if sub.Price == 0 {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Цена не может быть 0",
		})
		return nil
	}
	if sub.ServiceName == "" {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Имя сервиса не может быть пустым",
		})
		return nil
	}
	err = r.DB.Create(sub).Error
	if err != nil {
		ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Ошибка создания подписки",
		})
		return err
	}
	ctx.Status(http.StatusCreated).JSON(&fiber.Map{
		"message": "Подписка успешно создана!",
		"data":    sub,
	})
	return nil
}

// @Summary Получение списка подписок по user_id
// @Description Получение подписок по user_id
// @Tags подписки
// @Accept json
// @Produce json
// @Param user_id query string true "ID пользователя"
// @Success 200 {object} map[string]interface{} "Успешно найденные подписки"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /list [get]
func (r *Repository) GetSubsList(ctx *fiber.Ctx) error {
	UserID := ctx.Query("user_id")
	subs := &[]models.Subs{}
	if UserID == "" {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Требуется ID",
		})
		return nil
	}
	err := r.DB.Where("user_id = ?", UserID).Find(subs).Error
	if err != nil {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Не удалось найти подписки по этому ID",
		})
		return nil
	}
	ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Подписки по этому ID успешно найдены",
		"data":    subs,
	})
	return nil
}

// @Summary Получение общей стоимости подписок
// @Description Получение общей стоимости подписок по user_id, названию сервиса(подписки) в выбранный период
// @Tags подписки
// @Accept json
// @Produce json
// @Param user_id query string true "ID пользователя"
// @Param service_name query string true "Название сервиса"
// @Param start_date query string true "Дата начала (MM-YYYY)"
// @Param end_date query string true "Дата конца (MM-YYYY)"
// @Success 200 {object} map[string]interface{} "Общая стоимость успешно рассчитана"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /summary [get]
func (r *Repository) GetSummaryCost(ctx *fiber.Ctx) error {
	var totalCost int64
	subs := &models.Subs{}
	userID := ctx.Query("user_id")
	serviceName := ctx.Query("service_name")
	startDate := ctx.Query("start_date")
	endDate := ctx.Query("end_date")
	if startDate == "" || endDate == "" || userID == "" || serviceName == "" {
		return ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Поля start_date, end_date, user_id и service_name обязательны для заполнения.",
		})
	}
	res := r.DB.Model(subs).
		Select("COALESCE(SUM(price), 0)").
		Where("user_id = ?", userID).
		Where("service_name = ?", serviceName).
		Where("start_date >= ?", startDate).
		Where("start_date <= ?", endDate).
		Scan(&totalCost)
	if res.Error != nil {
		ctx.Status(http.StatusInternalServerError).JSON(fiber.Map{
			"message": "Ошибка расчета общей стоимости",
		})
		return res.Error
	}
	ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message":    "Расчет общей стоимости выполнен успешно",
		"services":   serviceName,
		"start_date": startDate,
		"end_date":   endDate,
		"total_cost": totalCost,
	})
	return nil
}

// @Summary Получение подписки по ID
// @Description Полученик подписки по её ID
// @Tags подписки
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Success 200 {object} map[string]interface{} "Подписка успешно найдена"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 404 {object} map[string]interface{} "Не найдено"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /sub/{id} [get]
func (r *Repository) GetSubByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	sub := &models.Subs{}
	if id == "" {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "ID не может быть пустым",
		})
		return nil
	}
	err := r.DB.Where("id = ?", id).First(sub).Error
	if err != nil {
		ctx.Status(http.StatusNotFound).JSON(&fiber.Map{
			"message": "Не удалось найти подписку по этому ID",
		})
		return err
	}
	ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Подписка успешно найдена",
		"data":    sub,
	})
	return nil
}

// @Summary Обновить подписку по ID
// @Description Обновить подписку по её ID
// @Tags подписки
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Param subscription body SubChange true "Данные подписки для обновления"
// @Success 200 {object} map[string]interface{} "Подписка успешно обновлена"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /update/{id} [put]
func (r *Repository) ChangeSubByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	sub := &models.Subs{}
	if id == "" {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "ID не может быть пустым",
		})
		return nil
	}
	var request SubChange
	err := ctx.BodyParser(&request)
	if err != nil {
		ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Ошибка разбора запроса",
		})
		return err
	}
	if request.Price == 0 {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "Цена не может быть 0",
		})
		return nil
	}
	err = r.DB.Model(sub).Where("id = ?", id).Updates(map[string]interface{}{
		"service_name": request.ServiceName,
		"price":        request.Price,
		"start_date":   request.StartDate,
		"end_date":     request.EndDate,
	}).Error
	if err != nil {
		ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Не удалось обновить",
		})
		return err
	}
	ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Подписка была обновлена",
	})
	return nil
}

// @Summary Удаление подписки по ID
// @Description Удалить подписку по её ID
// @Tags подписки
// @Accept json
// @Produce json
// @Param id path string true "ID подписки"
// @Success 200 {object} map[string]interface{} "Подписка успешно удалена"
// @Failure 400 {object} map[string]interface{} "Некорректный запрос"
// @Failure 500 {object} map[string]interface{} "Ошибка сервера"
// @Router /delete/{id} [delete]
func (r *Repository) DeleteByID(ctx *fiber.Ctx) error {
	id := ctx.Params("id")
	sub := &models.Subs{}
	if id == "" {
		ctx.Status(http.StatusBadRequest).JSON(&fiber.Map{
			"message": "ID не может быть пустым",
		})
		return nil
	}
	err := r.DB.Delete(sub, id).Error
	if err != nil {
		ctx.Status(http.StatusInternalServerError).JSON(&fiber.Map{
			"message": "Ошибка удаления подписки",
		})
		return err
	}
	ctx.Status(http.StatusOK).JSON(&fiber.Map{
		"message": "Подписка успешно удалена",
	})
	return nil
}
