package rest

import (
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/handlers/rest/middleware"
	"github.com/alexey-dobry/medical-service/internal/services/user_service/internal/usecase"
	"github.com/gofiber/fiber/v2"
)

const minPasswordLength = 8

func (s *RESTServer) handleCreatePatientProfile() fiber.Handler {
	type registerRequest struct {
		FirstName  string `json:"name"`
		LastName   string `json:"surname"`
		MiddleName string `json:"patronymic"`
		Email      string `json:"email"`
		Phone      string `json:"phone_number"`
		Sex        string `json:"sex"`
		Password   string `json:"password"`
		BirthDate  string `json:"birth_date"`
	}

	return func(c *fiber.Ctx) error {
		var (
			req         *registerRequest
			photoUpload *usecase.PhotoUpload
		)

		// Принимаем два формата: обычный JSON или multipart/form-data
		if form, err := c.MultipartForm(); err == nil {
			data := form.Value["data"]
			if len(data) != 1 || json.Unmarshal([]byte(data[0]), req) != nil {
				return errorJSON(c, fiber.StatusBadRequest, "'data' form field must contain valid JSON")
			}

			if files := form.File["photo"]; len(files) > 0 {
				file, err := files[0].Open()
				if err != nil {
					return errorJSON(c, fiber.StatusBadRequest, "failed to read 'photo'")
				}
				defer file.Close()

				photoUpload = &usecase.PhotoUpload{
					Name:     files[0].Filename,
					MimeType: files[0].Header.Get("Content-Type"),
					Size:     files[0].Size,
					Content:  file,
				}
			}
		} else if err := c.BodyParser(req); err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "invalid request body")
		}

		birthDate, err := time.Parse(time.DateOnly, req.BirthDate)
		if err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "birth_date must be in YYYY-MM-DD format")
		}

		tmpPhoto, err := s.photo.Upload(c.UserContext(), photoUpload)
		if err != nil {
			return errorJSON(c, fiber.StatusInternalServerError, "failed to upload photo")
		}

		patientData := usecase.PatientRegistration{
			FirstName:  req.FirstName,
			MiddleName: req.MiddleName,
			Phone:      req.Phone,
			Email:      req.Email,
			Sex:        req.Sex,
			BirthDate:  birthDate,
			Password:   req.Password,
			Photo:      &tmpPhoto,
		}

		err = s.registration.RegisterPatient(c.UserContext(), patientData)
		if errors.Is(err, usecase.ErrInvalidPhoto) {
			return errorJSON(c, fiber.StatusBadRequest, err.Error())
		} else if errors.Is(err, usecase.ErrAlreadyExists) {
			return errorJSON(c, fiber.StatusConflict, "user with this email already exists")
		} else if err != nil {
			s.logger.Errorf("failed to create new patient: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		return c.SendStatus(fiber.StatusCreated)
	}
}

func (s *RESTServer) handleCreateDoctor() fiber.Handler {
	type createDoctorRequest struct {
		FirstName      string   `json:"first_name"`
		MiddleName     string   `json:"middle_name"`
		LastName       string   `json:"last_name"`
		Phone          string   `json:"phone"`
		Email          string   `json:"email"`
		Password       string   `json:"password"`
		Sex            string   `json:"sex"`
		BirthDate      string   `json:"birth_date"`
		Specialty      string   `json:"specialty"`
		WorkExperience string   `json:"work_experience"`
		Description    string   `json:"description"`
		Services       []string `json:"services"`
	}

	return func(c *fiber.Ctx) error {
		var req *createDoctorRequest
		form, err := c.MultipartForm()

		data := form.Value["data"]
		if len(data) != 1 || json.Unmarshal([]byte(data[0]), &req) != nil {
			return errorJSON(c, fiber.StatusBadRequest, "'data' form field must contain valid JSON")
		}

		files := form.File["photo"]
		if len(files) < 1 {
			return errorJSON(c, fiber.StatusBadRequest, "photo is required for doctor registration")
		}

		file, err := files[0].Open()
		if err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "failed to read 'photo'")
		}
		defer file.Close()

		photoUpload := &usecase.PhotoUpload{
			Name:     files[0].Filename,
			MimeType: files[0].Header.Get("Content-Type"),
			Size:     files[0].Size,
			Content:  file,
		}

		tmpPhoto, err := s.photo.Upload(c.UserContext(), photoUpload)
		if err != nil {
			return errorJSON(c, fiber.StatusInternalServerError, "failed to upload photo")
		}

		birthDate, err := time.Parse(time.DateOnly, req.BirthDate)
		if err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "birth_date must be in YYYY-MM-DD format")
		}

		workExperience, err := strconv.Atoi(req.WorkExperience)
		if err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "work_experience must be an integer")
		}

		doctorData := usecase.DoctorRegistration{
			FirstName:  req.FirstName,
			MiddleName: req.MiddleName,
			Phone:      req.Phone,
			Email:      req.Email,
			Sex:        req.Sex,
			BirthDate:  birthDate,

			Specialty:      req.Specialty,
			WorkExperience: workExperience,
			Description:    req.Description,
			Services:       req.Services,

			Password: req.Password,
			Photo:    &tmpPhoto,
		}

		err = s.registration.RegisterDoctor(c.UserContext(), doctorData)
		switch {
		case errors.Is(err, usecase.ErrInvalidPhoto):
			return errorJSON(c, fiber.StatusBadRequest, err.Error())
		case errors.Is(err, usecase.ErrAlreadyExists):
			return errorJSON(c, fiber.StatusConflict, "user with this email already exists")
		case err != nil:
			s.logger.Errorf("Failed to create doctor: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		return c.SendStatus(fiber.StatusCreated)
	}
}

func (s *RESTServer) handleGetMyProfile() fiber.Handler {
	type getMyProfileResponse struct {
		Name            string `json:"name"`
		LastName        string `json:"surname"`
		MiddleName      string `json:"patronymic"`
		Email           string `json:"email"`
		Phone           string `json:"phone_number"`
		Sex             string `json:"sex"`
		BirthDate       string `json:"birth_date"`
		ProfilePhotoURL string `json:"profile_photo_url"`
	}

	return func(c *fiber.Ctx) error {
		identity, err := middleware.IdentityFrom(c)
		if err != nil {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		patient, err := s.profile.Get(c.UserContext(), identity.UserID)
		if err != nil {
			s.logger.Errorf("Failed to get patient profile: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		profilePictureURL, err := s.photo.GetPresignedURL(c.UserContext(), patient.ID)
		if err != nil {
			s.logger.Errorf("Failed to generate presigned url for profile picture: %w", err)
			return c.SendStatus(fiber.StatusInternalServerError)
		}

		resp := getMyProfileResponse{
			Name:            patient.FirstName,
			LastName:        patient.LastName,
			MiddleName:      patient.MiddleName,
			Email:           patient.Email,
			Phone:           patient.Phone,
			Sex:             patient.Sex,
			BirthDate:       patient.BirthDate.Format(time.DateOnly),
			ProfilePhotoURL: profilePictureURL,
		}

		return c.Status(fiber.StatusOK).JSON(resp)
	}
}

func (s *RESTServer) handleUpdateProfile() fiber.Handler {
	return func(c *fiber.Ctx) error {
		identity, err := middleware.IdentityFrom(c)
		if err != nil {
			return c.SendStatus(fiber.StatusUnauthorized)
		}

		var updateDTO map[string]interface{}
		if err = c.BodyParser(&updateDTO); err != nil {
			return errorJSON(c, fiber.StatusBadRequest, "invalid request body")
		}

		err = s.profile.Update(c.UserContext(), identity.UserID, updateDTO)
		if err != nil {
			s.logger.Errorf("Failed to o update user data: %w", err)
			return errorJSON(c, fiber.StatusInternalServerError, "Failed to update user data")
		}

		return c.SendStatus(fiber.StatusOK)
	}
}

func (s *RESTServer) handleSearchDoctors() fiber.Handler {
	type doctorPreview struct {
		ID             string `json:"id"`
		Name           string `json:"name"`
		Surname        string `json:"surname"`
		Patronymic     string `json:"patronymic"`
		Specialty      string `json:"specialty"`
		WorkExperience int    `json:"work_experience"`
		Photo          string `json:"photo"`
	}

	type response struct {
		Doctors []doctorPreview `json:"doctorsPreviews"`
	}

	return func(c *fiber.Ctx) error {
		searchParams := usecase.SearchParams{
			FirstName:  c.Query("first_name"),
			MiddleName: c.Query("middle_name"),
			LastName:   c.Query("last_name"),
			Sex:        c.Query("sex"),
			Specialty:  c.Query("specialty"),
		}

		if services := c.Query("services"); services != "" {
			searchParams.Services = strings.Split(services, ",")
		}

		ds, err := s.doctorDirectory.Search(c.UserContext(), searchParams)
		if err != nil {
			s.logger.Errorf("Failed to search doctors: %w", err)
			return errorJSON(c, fiber.StatusInternalServerError, "Failed to search doctor data")
		}

		doctors := make([]doctorPreview, len(ds))
		for _, doctor := range ds {
			profilePictureURL := "some_default_path"
			profilePictureURL, err := s.photo.GetPresignedURL(c.UserContext(), doctor.ID)
			if err != nil {
				s.logger.Errorf("Failed to generate presigned url for profile picture: %w", err)
			}

			doctors = append(doctors, doctorPreview{
				ID:             doctor.ID,
				Name:           doctor.Name,
				Surname:        doctor.Surname,
				Patronymic:     doctor.Patronymic,
				Specialty:      doctor.Specialty,
				WorkExperience: doctor.WorkExperience,
				Photo:          profilePictureURL,
			})
		}

		return c.Status(fiber.StatusOK).JSON(response{
			Doctors: doctors,
		})
	}
}

func (s *RESTServer) handleGetDoctorCard() fiber.Handler {
	type response struct {
		ID             string   `json:"id"`
		Name           string   `json:"name"`
		Surname        string   `json:"surname"`
		Patronymic     string   `json:"patronymic"`
		Specialty      string   `json:"specialty"`
		WorkExperience int      `json:"work_experience"`
		Description    string   `json:"description"`
		Services       []string `json:"services"`
		Photo          string   `json:"photo"`
	}

	return func(c *fiber.Ctx) error {
		doctorID := c.Params("doctor_id")

		card, err := s.doctorDirectory.GetCard(c.UserContext(), doctorID)
		if err != nil {
			s.logger.Errorf("Failed to get doctor card: %w", err)
			return errorJSON(c, fiber.StatusInternalServerError, "Failed to get doctor card")
		}

		profilePictureURL := "some_default_path"
		profilePictureURL, err = s.photo.GetPresignedURL(c.UserContext(), doctorID)
		if err != nil {
			s.logger.Errorf("Failed to generate presigned url for profile picture: %w", err)
		}

		return c.Status(fiber.StatusOK).JSON(response{
			ID:             doctorID,
			Name:           card.Name,
			Surname:        card.Surname,
			Patronymic:     card.Patronymic,
			Specialty:      card.Specialty,
			WorkExperience: card.WorkExperience,
			Description:    card.Description,
			Services:       card.Services,
			Photo:          profilePictureURL,
		})
	}
}

func (s *RESTServer) handleDeleteDoctor() fiber.Handler {
	return func(c *fiber.Ctx) error {
		doctorID := c.Params("doctor_id")

		if err := s.photo.Remove(c.UserContext(), doctorID); err != nil {
			s.logger.Errorf("Failed to delete doctor: %w", err)
			return errorJSON(c, fiber.StatusInternalServerError, "Failed to delete doctor")
		}

		if err := s.doctorAdmin.Delete(c.UserContext(), doctorID); err != nil {
			s.logger.Errorf("Failed to delete doctor: %w", err)
			return errorJSON(c, fiber.StatusInternalServerError, "Failed to delete doctor")
		}

		return c.SendStatus(fiber.StatusOK)
	}
}
