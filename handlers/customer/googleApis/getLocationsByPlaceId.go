package googleApiHandlers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"

	"github.com/gofiber/fiber/v2"
)

type AddressComponent struct {
	LongName  string   `json:"long_name"`
	ShortName string   `json:"short_name"`
	Types     []string `json:"types"`
}

type PlaceDetailsResponse struct {
	AddressComponents []AddressComponent `json:"address_components"`
}

type ApiResponse struct {
	Status  bool   `json:"status"`
	Message string `json:"message"`
	Data    struct {
		Country     string  `json:"country"`
		CountryCode string  `json:"countryCode"`
		State       string  `json:"state"`
		City        string  `json:"city"`
		Latitude    float64 `json:"latitude"`
		Longitude   float64 `json:"longitude"`
	} `json:"data"`
}

// @Summary Fetch Google Place Details
// @Description Get place address components from Google Places Details API
// @Tags google APIs
// @Produce json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param place_id query string true "Place ID"
// @Success 200 {object} ApiResponse
// @Router /place-details [get]
func GooglePlaceAddressComponents(c *fiber.Ctx) error {
	placeID := c.Query("place_id", "")

	if placeID == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ApiResponse{
			Status:  false,
			Message: "place_id parameter is required",
		})
	}  

	var apiKey = os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/place/details/json&place_id=%s&key=%s", placeID, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiResponse{
			Status:  false,
			Message: "Error calling Google Place Details API",
		})
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiResponse{
			Status:  false,
			Message: "Invalid place_id or error in API response",
		})
	}

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiResponse{
			Status:  false,
			Message: "Error reading API response",
		})
	}

	// Check if the response contains an "error_message" field indicating an error
	var errorResp struct {
		ErrorMessage string `json:"error_message"`
	}
	if err := json.Unmarshal(body, &errorResp); err == nil && errorResp.ErrorMessage != "" {
		return c.Status(fiber.StatusBadRequest).JSON(ApiResponse{
			Status:  false,
			Message: errorResp.ErrorMessage,
		})
	}

	var placeDetailsResp struct {
		Result struct {
			PlaceDetailsResponse
			Geometry struct {
				Location struct {
					Lat float64 `json:"lat"`
					Lng float64 `json:"lng"`
				} `json:"location"`
			} `json:"geometry"`
		} `json:"result"`
	}

	err = json.Unmarshal(body, &placeDetailsResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiResponse{
			Status:  false,
			Message: "Error parsing API response",
		})
	}

	apiResponse := ApiResponse{
		Status:  true,
		Message: "Successfully fetched data",
		Data: struct {
			Country     string  `json:"country"`
			CountryCode string  `json:"countryCode"`
			State       string  `json:"state"`
			City        string  `json:"city"`
			Latitude    float64 `json:"latitude"`
			Longitude   float64 `json:"longitude"`
		}{},
	}

	// Populate response data from address components
	for _, component := range placeDetailsResp.Result.AddressComponents {
		// Include only specific types: country, locality, administrative_area_level_1
		if contains(component.Types, "country") {
			apiResponse.Data.Country = component.LongName
			apiResponse.Data.CountryCode = component.ShortName
		} else if contains(component.Types, "locality") {
			apiResponse.Data.City = component.LongName
		} else if contains(component.Types, "administrative_area_level_1") {
			apiResponse.Data.State = component.LongName
		}
	}

	// Populate latitude and longitude
	apiResponse.Data.Latitude = placeDetailsResp.Result.Geometry.Location.Lat
	apiResponse.Data.Longitude = placeDetailsResp.Result.Geometry.Location.Lng

	return c.JSON(apiResponse)
}

// Helper function to check if a slice contains a specific value
func contains(slice []string, target string) bool {
	for _, item := range slice {
		if item == target {
			return true
		}
	}
	return false
}
