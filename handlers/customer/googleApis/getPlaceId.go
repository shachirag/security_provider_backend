package googleApiHandlers

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
)

type Prediction struct {
	Description string `json:"description"`
	PlaceID     string `json:"place_id"`
}

type AutocompleteResponse struct {
	Predictions []Prediction `json:"predictions"`
}

type ApiRes struct {
	Status  bool         `json:"status"`
	Message string       `json:"message"`
	Data    []Prediction `json:"data"`
}

// @Summary Fetch Google Places Autocomplete Results
// @Description Get predictions from Google Places Autocomplete API
// @Tags google APIs
// @Produce json
//
//	@Param Authorization header	string true	"Authentication header"
//
// @Param input query string true "Input for Autocomplete"
// @Success 200 {object} ApiRes
// @Router /placeId [get]
func GooglePlacesAutocomplete(c *fiber.Ctx) error {
	// Read the input query parameter from the request
	input := c.Query("input", "")

	if input == "" {
		return c.Status(fiber.StatusBadRequest).JSON(ApiRes{
			Status:  false,
			Message: "Input parameter 'input' is required",
		})
	}

	// Remove spaces from the input
	input = strings.ReplaceAll(input, " ", "")

	var apiKey = os.Getenv("GOOGLE_API_KEY")
	apiURL := fmt.Sprintf("https://maps.googleapis.com/maps/api/place/autocomplete/json?input=%s&key=%s", input, apiKey)

	response, err := http.Get(apiURL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiRes{
			Status:  false,
			Message: "Error calling Google Places API",
		})
	}
	defer response.Body.Close()

	body, err := ioutil.ReadAll(response.Body)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiRes{
			Status:  false,
			Message: "Error reading API response",
		})
	}

	var autocompleteResp AutocompleteResponse
	err = json.Unmarshal(body, &autocompleteResp)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(ApiRes{
			Status:  false,
			Message: "Error parsing API response",
		})
	}

	apiResponse := ApiRes{
		Status:  true,
		Message: "Successfully fetched data",
		Data:    append([]Prediction{}, autocompleteResp.Predictions...), // Use the variadic form of append
	}

	return c.JSON(apiResponse)
}
