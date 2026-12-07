package httpapi

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"net/url"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const catalogUploadLimit = 25 << 20
const cloudinaryResourceLimit = 50 << 20

var catalogFields = map[string]map[string]string{
	"tour_packages": {
		"destination_id": "scalar", "name": "scalar", "slug": "scalar", "package_code": "scalar",
		"duration_days": "scalar", "duration_nights": "scalar", "difficulty_level": "scalar",
		"group_size_min": "scalar", "group_size_max": "scalar", "private_tour_available": "scalar",
		"private_tour_price": "scalar", "description": "scalar", "short_description": "scalar",
		"highlights": "array", "included_items": "array", "excluded_items": "array", "what_to_bring": "array",
		"physical_rating": "scalar", "cultural_rating": "scalar", "wildlife_rating": "scalar",
		"adventure_rating": "scalar", "luxury_rating": "scalar", "base_price": "scalar",
		"price_currency": "scalar", "discount_percentage": "scalar", "featured_image": "scalar",
		"gallery_images": "array", "video_url": "scalar", "cancellation_policy": "scalar",
		"terms_conditions": "scalar", "min_age": "scalar", "max_age": "scalar",
		"health_requirements": "scalar", "meta_title": "scalar", "meta_description": "scalar",
		"meta_keywords": "array", "is_featured": "scalar", "is_active": "scalar",
	},
	"destinations": {
		"name": "scalar", "slug": "scalar", "country": "scalar", "region": "scalar",
		"description": "scalar", "short_description": "scalar", "latitude": "scalar", "longitude": "scalar",
		"best_time_to_visit": "scalar", "how_to_get_there": "scalar", "visa_requirements": "scalar",
		"health_safety": "scalar", "currency": "scalar", "languages": "array", "timezone": "scalar",
		"featured_image": "scalar", "gallery_images": "array", "meta_title": "scalar",
		"meta_description": "scalar", "meta_keywords": "array", "is_featured": "scalar", "is_active": "scalar",
	},
	"hotels": {
		"destination_id": "scalar", "name": "scalar", "slug": "scalar", "hotel_type": "scalar",
		"star_rating": "scalar", "description": "scalar", "short_description": "scalar", "address": "scalar",
		"latitude": "scalar", "longitude": "scalar", "check_in_time": "scalar", "check_out_time": "scalar",
		"amenities": "array", "room_types": "json", "featured_image": "scalar", "gallery_images": "array",
		"contact_phone": "scalar", "contact_email": "scalar", "website": "scalar",
		"price_per_night": "scalar", "price_currency": "scalar", "is_active": "scalar",
	},
}

func registerCatalogAdminRoutes(mux *http.ServeMux, a *API) {
	admin := func(h http.HandlerFunc) http.Handler {
		return a.requireRole(h, "admin")
	}

	mux.Handle("GET /api/tours/admin/stats", admin(a.adminTourStats))
	mux.Handle("GET /api/tours/{first}/{second}", admin(a.adminTourNestedRoute))
	mux.Handle("POST /api/tours", admin(a.adminCreateTour))
	mux.Handle("PUT /api/tours/{id}", admin(a.adminUpdateTour))
	mux.Handle("DELETE /api/tours/{id}", admin(a.adminDeleteTour))
	mux.Handle("POST /api/tours/{id}/itinerary", admin(a.adminAddItinerary))
	mux.Handle("PUT /api/tours/{id}/itinerary/bulk", admin(a.adminBulkItinerary))
	mux.Handle("PATCH /api/tours/{id}/itinerary/{itineraryId}", admin(a.adminUpdateItinerary))
	mux.Handle("DELETE /api/tours/{id}/itinerary/{itineraryId}", admin(a.adminDeleteItinerary))
	mux.Handle("GET /api/tours/{id}/availability", admin(a.adminListAvailability))
	mux.Handle("PUT /api/tours/{id}/availability", admin(a.adminBulkAvailability))
	mux.Handle("POST /api/tours/{id}/availability", admin(a.adminAddAvailability))
	mux.Handle("PATCH /api/tours/{id}/availability/{availabilityId}", admin(a.adminUpdateAvailability))
	mux.Handle("DELETE /api/tours/{id}/availability/{availabilityId}", admin(a.adminDeleteAvailability))

	mux.Handle("POST /api/destinations", admin(a.adminCreateDestination))
	mux.Handle("PATCH /api/destinations/{id}", admin(a.adminUpdateDestination))
	mux.Handle("DELETE /api/destinations/{id}", admin(a.adminDeleteDestination))

	mux.Handle("GET /api/hotels/admin/stats", admin(a.adminHotelStats))
	mux.Handle("POST /api/hotels", admin(a.adminCreateHotel))
	mux.Handle("PATCH /api/hotels/{id}", admin(a.adminUpdateHotel))
	mux.Handle("DELETE /api/hotels/{id}", admin(a.adminDeleteHotel))
	mux.Handle("POST /api/hotels/{hotelId}/room-types", admin(a.adminAddRoomType))
	mux.Handle("PATCH /api/hotels/{hotelId}/room-types/{roomTypeIndex}", admin(a.adminUpdateRoomType))
	mux.Handle("DELETE /api/hotels/{hotelId}/room-types/{roomTypeIndex}", admin(a.adminDeleteRoomType))
}

func (a *API) adminTourNestedRoute(w http.ResponseWriter, r *http.Request) {
	if r.PathValue("first") == "admin" {
		a.adminGetTour(w, r)
		return
	}
	if r.PathValue("second") == "itinerary" {
		a.adminListItinerary(w, r)
		return
	}
	write(w, http.StatusNotFound, map[string]any{"success": false, "message": "Route not found"})
}

func (a *API) adminTourStats(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	overall, err := a.queryOneMap(r.Context(), `SELECT COUNT(*) AS total_tours,
		COALESCE(SUM(booking_count),0) AS total_bookings,
		COALESCE(SUM(views_count),0) AS total_views,
		COALESCE(AVG(base_price),0) AS average_price
		FROM tour_packages WHERE is_active=TRUE`)
	if err != nil {
		fail(w, err)
		return
	}
	popular, err := a.queryMaps(r.Context(), `SELECT name,booking_count,views_count
		FROM tour_packages WHERE is_active=TRUE ORDER BY booking_count DESC LIMIT 5`)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"overall": overall, "popular": popular}})
}

func (a *API) adminGetTour(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	id := r.PathValue("second")
	tour, err := a.queryOneMap(r.Context(), `SELECT * FROM tour_packages WHERE id=$1`, id)
	if err != nil {
		fail(w, err)
		return
	}
	if tour == nil {
		catalogNotFound(w, "Tour package not found")
		return
	}
	itinerary, err := a.queryMaps(r.Context(), `SELECT * FROM tour_itineraries WHERE tour_package_id=$1 ORDER BY day_number`, id)
	if err != nil {
		fail(w, err)
		return
	}
	availability, err := a.queryMaps(r.Context(), `SELECT * FROM tour_availability
		WHERE tour_package_id=$1 AND start_date >= CURRENT_DATE AND start_date < CURRENT_DATE + INTERVAL '12 months'
		ORDER BY start_date`, id)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{
		"tour": tour, "itinerary": itinerary, "availability": availability,
	}})
}

func (a *API) adminCreateTour(w http.ResponseWriter, r *http.Request) {
	data, _, ok := a.catalogRequest(w, r, "tour_packages", "")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok {
		return
	}
	a.catalogInsert(w, r, "tour_packages", data, http.StatusCreated)
}

func (a *API) adminUpdateTour(w http.ResponseWriter, r *http.Request) {
	data, _, ok := a.catalogRequest(w, r, "tour_packages", "")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok {
		return
	}
	a.catalogUpdate(w, r, "tour_packages", r.PathValue("id"), data, http.StatusOK, "Tour package not found")
}

func (a *API) adminDeleteTour(w http.ResponseWriter, r *http.Request) {
	a.catalogSoftDelete(w, r, "tour_packages", r.PathValue("id"), "Tour package deactivated successfully", "Tour package not found")
}

func (a *API) adminListItinerary(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	items, err := a.queryMaps(r.Context(), `SELECT * FROM tour_itineraries WHERE tour_package_id=$1 ORDER BY day_number`, r.PathValue("first"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": items})
}

var itineraryFields = map[string]string{
	"day_number": "scalar", "title": "scalar", "description": "scalar",
	"accommodation_type": "scalar", "accommodation_name": "scalar",
	"accommodation_description": "scalar", "meals_included": "array", "activities": "array",
	"distance_traveled": "scalar", "travel_time": "scalar", "elevation_gain": "scalar",
	"highlights": "array", "images": "array",
}

func (a *API) adminAddItinerary(w http.ResponseWriter, r *http.Request) {
	data, ok := readCatalogBody(w, r, itineraryFields)
	if !ok {
		return
	}
	data["tour_package_id"] = r.PathValue("id")
	item, err := insertReturning(r.Context(), a, "tour_itineraries", data, append([]string{"tour_package_id"}, sortedKeys(dataWithout(data, "tour_package_id"))...))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": item})
}

func (a *API) adminBulkItinerary(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Itineraries []map[string]any `json:"itineraries"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Itineraries == nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "itineraries must be an array"})
		return
	}
	id := r.PathValue("id")
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `DELETE FROM tour_itineraries WHERE tour_package_id=$1`, id); err != nil {
		fail(w, err)
		return
	}
	created := make([]map[string]any, 0, len(body.Itineraries))
	for _, row := range body.Itineraries {
		data := filterCatalogFields(row, itineraryFields)
		data["tour_package_id"] = id
		item, insertErr := insertReturningTx(r.Context(), tx, "tour_itineraries", data, append([]string{"tour_package_id"}, sortedKeys(dataWithout(data, "tour_package_id"))...))
		if insertErr != nil {
			fail(w, insertErr)
			return
		}
		created = append(created, item)
	}
	if err := tx.Commit(r.Context()); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": created})
}

func (a *API) adminUpdateItinerary(w http.ResponseWriter, r *http.Request) {
	data, ok := readCatalogBody(w, r, itineraryFields)
	if !ok {
		return
	}
	a.updateChildResource(w, r, "tour_itineraries", r.PathValue("itineraryId"), "tour_package_id", data)
}

func (a *API) adminDeleteItinerary(w http.ResponseWriter, r *http.Request) {
	a.deleteChildResource(w, r, "tour_itineraries", r.PathValue("itineraryId"), "tour_package_id")
}

var availabilityFields = map[string]string{
	"start_date": "scalar", "end_date": "scalar", "total_slots": "scalar",
	"available_slots": "scalar", "special_price": "scalar", "is_available": "scalar",
}

func (a *API) adminListAvailability(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	items, err := a.queryMaps(r.Context(), `SELECT * FROM tour_availability WHERE tour_package_id=$1 ORDER BY start_date`, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": items})
}

func (a *API) adminAddAvailability(w http.ResponseWriter, r *http.Request) {
	data, ok := readCatalogBody(w, r, availabilityFields)
	if !ok {
		return
	}
	data["tour_package_id"] = r.PathValue("id")
	if _, exists := data["available_slots"]; !exists {
		data["available_slots"] = data["total_slots"]
	}
	fields := append([]string{"tour_package_id"}, sortedKeys(dataWithout(data, "tour_package_id"))...)
	item, err := insertReturning(r.Context(), a, "tour_availability", data, fields)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusCreated, map[string]any{"status": "success", "data": item})
}

func (a *API) adminBulkAvailability(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Availability []map[string]any `json:"availability"`
	}
	if !decodeBody(w, r, &body) {
		return
	}
	if body.Availability == nil {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "availability must be an array"})
		return
	}
	id := r.PathValue("id")
	tx, err := a.db.Begin(r.Context())
	if err != nil {
		fail(w, err)
		return
	}
	defer tx.Rollback(r.Context())
	if _, err = tx.Exec(r.Context(), `DELETE FROM tour_availability WHERE tour_package_id=$1 AND start_date >= CURRENT_DATE`, id); err != nil {
		fail(w, err)
		return
	}
	for _, item := range body.Availability {
		data := filterCatalogFields(item, availabilityFields)
		if _, exists := data["available_slots"]; !exists {
			data["available_slots"] = data["total_slots"]
		}
		data["tour_package_id"] = id
		fields := append([]string{"tour_package_id"}, sortedKeys(dataWithout(data, "tour_package_id"))...)
		if _, err = insertReturningTx(r.Context(), tx, "tour_availability", data, fields); err != nil {
			fail(w, err)
			return
		}
	}
	if err := tx.Commit(r.Context()); err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": "Availability updated successfully"})
}

func (a *API) adminUpdateAvailability(w http.ResponseWriter, r *http.Request) {
	data, ok := readCatalogBody(w, r, availabilityFields)
	if !ok {
		return
	}
	a.updateChildResource(w, r, "tour_availability", r.PathValue("availabilityId"), "tour_package_id", data)
}

func (a *API) adminDeleteAvailability(w http.ResponseWriter, r *http.Request) {
	a.deleteChildResource(w, r, "tour_availability", r.PathValue("availabilityId"), "tour_package_id")
}

func (a *API) adminCreateDestination(w http.ResponseWriter, r *http.Request) {
	data, uploads, ok := a.catalogRequest(w, r, "destinations", "nyle-travel/destinations")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok || !a.applyCatalogImages(w, r, data, uploads, "nyle-travel/destinations") {
		return
	}
	a.catalogInsert(w, r, "destinations", data, http.StatusCreated)
}

func (a *API) adminUpdateDestination(w http.ResponseWriter, r *http.Request) {
	data, uploads, ok := a.catalogRequest(w, r, "destinations", "nyle-travel/destinations")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok || !a.applyCatalogImages(w, r, data, uploads, "nyle-travel/destinations") {
		return
	}
	if len(uploads["gallery_images"]) > 0 {
		existing, err := a.queryOneMap(r.Context(), `SELECT gallery_images FROM destinations WHERE id=$1`, r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		if existing == nil {
			catalogNotFound(w, "Destination not found")
			return
		}
		data["gallery_images"] = append(readStringArray(existing["gallery_images"]), readStringArray(data["gallery_images"])...)
	}
	a.catalogUpdate(w, r, "destinations", r.PathValue("id"), data, http.StatusOK, "Destination not found")
}

func (a *API) adminDeleteDestination(w http.ResponseWriter, r *http.Request) {
	a.catalogSoftDelete(w, r, "destinations", r.PathValue("id"), "", "Destination not found")
}

func (a *API) adminHotelStats(w http.ResponseWriter, r *http.Request) {
	if !a.requireDB(w) {
		return
	}
	stats, err := a.queryOneMap(r.Context(), `SELECT COUNT(*) AS total_hotels,
		COUNT(*) FILTER (WHERE star_rating=5) AS five_star_count,
		COUNT(*) FILTER (WHERE star_rating=4) AS four_star_count,
		COUNT(*) FILTER (WHERE star_rating=3) AS three_star_count,
		COUNT(*) FILTER (WHERE star_rating=2) AS two_star_count,
		COUNT(*) FILTER (WHERE star_rating=1) AS one_star_count,
		COALESCE(AVG(price_per_night),0) AS average_price,
		MIN(price_per_night) AS min_price,MAX(price_per_night) AS max_price
		FROM hotels`)
	if err != nil {
		fail(w, err)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": map[string]any{"stats": stats}})
}

func (a *API) adminCreateHotel(w http.ResponseWriter, r *http.Request) {
	data, uploads, ok := a.catalogRequest(w, r, "hotels", "nyle-travel/hotels")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok {
		return
	}
	if name, ok := data["name"].(string); ok && !catalogValuePresent(data["slug"]) {
		data["slug"] = catalogSlug(name)
	}
	if destinationID, exists := data["destination_id"]; exists && destinationID != nil && destinationID != "" {
		destination, err := a.queryOneMap(r.Context(), `SELECT id FROM destinations WHERE id=$1`, destinationID)
		if err != nil {
			fail(w, err)
			return
		}
		if destination == nil {
			catalogNotFound(w, "Destination not found")
			return
		}
	}
	if !a.geocodeHotel(w, r, data) || !a.applyCatalogImages(w, r, data, uploads, "nyle-travel/hotels") {
		return
	}
	a.catalogInsert(w, r, "hotels", data, http.StatusCreated)
}

func (a *API) adminUpdateHotel(w http.ResponseWriter, r *http.Request) {
	data, uploads, ok := a.catalogRequest(w, r, "hotels", "nyle-travel/hotels")
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}
	if !ok || !a.applyCatalogImages(w, r, data, uploads, "nyle-travel/hotels") {
		return
	}
	if len(uploads["gallery_images"]) > 0 {
		existing, err := a.queryOneMap(r.Context(), `SELECT gallery_images FROM hotels WHERE id=$1`, r.PathValue("id"))
		if err != nil {
			fail(w, err)
			return
		}
		if existing == nil {
			catalogNotFound(w, "Hotel not found")
			return
		}
		data["gallery_images"] = append(readStringArray(existing["gallery_images"]), readStringArray(data["gallery_images"])...)
	}
	a.catalogUpdate(w, r, "hotels", r.PathValue("id"), data, http.StatusOK, "Hotel not found")
}

func (a *API) adminDeleteHotel(w http.ResponseWriter, r *http.Request) {
	a.catalogSoftDelete(w, r, "hotels", r.PathValue("id"), "", "Hotel not found")
}

func (a *API) adminAddRoomType(w http.ResponseWriter, r *http.Request) {
	roomType, ok := readArbitraryCatalogBody(w, r)
	if !ok {
		return
	}
	a.changeRoomTypes(w, r, "add", -1, roomType)
}

func (a *API) adminUpdateRoomType(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("roomTypeIndex"))
	if err != nil || index < 0 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid room type index"})
		return
	}
	roomType, ok := readArbitraryCatalogBody(w, r)
	if !ok {
		return
	}
	a.changeRoomTypes(w, r, "update", index, roomType)
}

func (a *API) adminDeleteRoomType(w http.ResponseWriter, r *http.Request) {
	index, err := strconv.Atoi(r.PathValue("roomTypeIndex"))
	if err != nil || index < 0 {
		write(w, http.StatusBadRequest, map[string]any{"status": "fail", "message": "Invalid room type index"})
		return
	}
	a.changeRoomTypes(w, r, "delete", index, nil)
}

func (a *API) changeRoomTypes(w http.ResponseWriter, r *http.Request, action string, index int, input map[string]any) {
	if !a.requireDB(w) {
		return
	}
	id := r.PathValue("hotelId")
	row, err := a.queryOneMap(r.Context(), `SELECT room_types FROM hotels WHERE id=$1 AND is_active=TRUE`, id)
	if err != nil {
		fail(w, err)
		return
	}
	if row == nil {
		catalogNotFound(w, "Hotel not found")
		return
	}
	var rooms []map[string]any
	if raw := row["room_types"]; raw != nil {
		encoded, marshalErr := json.Marshal(raw)
		if marshalErr != nil || json.Unmarshal(encoded, &rooms) != nil {
			write(w, http.StatusInternalServerError, map[string]any{"success": false, "message": "Hotel room types contain invalid data"})
			return
		}
	}
	switch action {
	case "add":
		rooms = append(rooms, input)
	case "update", "delete":
		if index >= len(rooms) {
			catalogNotFound(w, "Room type not found")
			return
		}
		if action == "delete" {
			rooms = append(rooms[:index], rooms[index+1:]...)
		} else {
			for key, value := range input {
				rooms[index][key] = value
			}
		}
	}
	encoded, err := json.Marshal(rooms)
	if err != nil {
		fail(w, err)
		return
	}
	updated, err := a.queryOneMap(r.Context(), `UPDATE hotels SET room_types=$1,updated_at=CURRENT_TIMESTAMP
		WHERE id=$2 RETURNING room_types`, encoded, id)
	if err != nil {
		fail(w, err)
		return
	}
	status := http.StatusOK
	if action == "add" {
		status = http.StatusCreated
	}
	write(w, status, map[string]any{"status": "success", "data": map[string]any{"roomTypes": updated["room_types"]}})
}

func (a *API) catalogRequest(w http.ResponseWriter, r *http.Request, table, folder string) (map[string]any, map[string][]*multipart.FileHeader, bool) {
	if !a.requireDB(w) {
		return nil, nil, false
	}
	data, uploads, ok := readCatalogRequest(w, r, catalogFields[table], folder != "")
	return data, uploads, ok
}

func (a *API) catalogInsert(w http.ResponseWriter, r *http.Request, table string, data map[string]any, status int) {
	fields := sortedKeys(data)
	row, err := insertReturning(r.Context(), a, table, data, fields)
	if err != nil {
		fail(w, err)
		return
	}
	result := any(row)
	switch table {
	case "destinations":
		result = map[string]any{"destination": row}
	case "hotels":
		result = map[string]any{"hotel": row}
	}
	write(w, status, map[string]any{"status": "success", "data": result})
}

func (a *API) catalogUpdate(w http.ResponseWriter, r *http.Request, table, id string, data map[string]any, status int, missing string) {
	if !a.requireDB(w) {
		return
	}
	row, err := updateReturning(r.Context(), a, table, id, data)
	if err != nil {
		fail(w, err)
		return
	}
	if row == nil {
		catalogNotFound(w, missing)
		return
	}
	result := any(row)
	switch table {
	case "destinations":
		result = map[string]any{"destination": row}
	case "hotels":
		result = map[string]any{"hotel": row}
	}
	write(w, status, map[string]any{"status": "success", "data": result})
}

func (a *API) catalogSoftDelete(w http.ResponseWriter, r *http.Request, table, id, message, missing string) {
	if !a.requireDB(w) {
		return
	}
	row, err := a.queryOneMap(r.Context(), "UPDATE "+table+` SET is_active=FALSE,updated_at=CURRENT_TIMESTAMP WHERE id=$1 RETURNING id`, id)
	if err != nil {
		fail(w, err)
		return
	}
	if row == nil {
		catalogNotFound(w, missing)
		return
	}
	if message == "" {
		write(w, http.StatusNoContent, nil)
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "message": message})
}

func (a *API) updateChildResource(w http.ResponseWriter, r *http.Request, table, id, parentColumn string, data map[string]any) {
	if !a.requireDB(w) {
		return
	}
	row, err := updateChildReturning(r.Context(), a, table, id, parentColumn, r.PathValue("id"), data)
	if err != nil {
		fail(w, err)
		return
	}
	if row == nil {
		catalogNotFound(w, "Resource not found")
		return
	}
	write(w, http.StatusOK, map[string]any{"status": "success", "data": row})
}

func (a *API) deleteChildResource(w http.ResponseWriter, r *http.Request, table, id, parentColumn string) {
	if !a.requireDB(w) {
		return
	}
	row, err := a.queryOneMap(r.Context(), "DELETE FROM "+table+" WHERE id=$1 AND "+parentColumn+"=$2 RETURNING id", id, r.PathValue("id"))
	if err != nil {
		fail(w, err)
		return
	}
	if row == nil {
		catalogNotFound(w, "Resource not found")
		return
	}
	write(w, http.StatusNoContent, nil)
}

func (a *API) applyCatalogImages(w http.ResponseWriter, r *http.Request, data map[string]any, uploads map[string][]*multipart.FileHeader, folder string) bool {
	if len(uploads["featured_image"]) > 0 {
		secureURL, err := uploadCatalogImage(r.Context(), uploads["featured_image"][0], folder)
		if err != nil {
			write(w, http.StatusServiceUnavailable, map[string]any{"success": false, "message": err.Error()})
			return false
		}
		data["featured_image"] = secureURL
	}
	if len(uploads["gallery_images"]) > 0 {
		images := make([]string, 0, len(uploads["gallery_images"]))
		for _, file := range uploads["gallery_images"] {
			secureURL, err := uploadCatalogImage(r.Context(), file, folder+"/gallery")
			if err != nil {
				write(w, http.StatusServiceUnavailable, map[string]any{"success": false, "message": err.Error()})
				return false
			}
			images = append(images, secureURL)
		}
		data["gallery_images"] = images
	}
	return true
}

func uploadCatalogImage(ctx context.Context, file *multipart.FileHeader, folder string) (string, error) {
	return uploadCloudinaryResource(ctx, file, folder, "image")
}

func uploadCloudinaryResource(ctx context.Context, file *multipart.FileHeader, folder, resourceType string) (string, error) {
	cloud, key, secret := os.Getenv("CLOUDINARY_CLOUD_NAME"), os.Getenv("CLOUDINARY_API_KEY"), os.Getenv("CLOUDINARY_API_SECRET")
	if cloud == "" || key == "" || secret == "" {
		return "", errors.New("Cloudinary upload is not configured")
	}
	source, err := file.Open()
	if err != nil {
		return "", fmt.Errorf("Cloudinary upload failed: %w", err)
	}
	defer source.Close()
	content, err := io.ReadAll(io.LimitReader(source, cloudinaryResourceLimit+1))
	if err != nil || len(content) > cloudinaryResourceLimit {
		return "", errors.New("Cloudinary upload failed: file is too large or unreadable")
	}
	timestamp := strconv.FormatInt(time.Now().Unix(), 10)
	params := url.Values{"folder": {folder}, "timestamp": {timestamp}}
	signature := cloudinarySignature(params, secret)
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	if err := writer.WriteField("api_key", key); err != nil {
		return "", err
	}
	if err := writer.WriteField("timestamp", timestamp); err != nil {
		return "", err
	}
	if err := writer.WriteField("folder", folder); err != nil {
		return "", err
	}
	if err := writer.WriteField("signature", signature); err != nil {
		return "", err
	}
	part, err := writer.CreateFormFile("file", file.Filename)
	if err != nil {
		return "", err
	}
	if _, err := part.Write(content); err != nil {
		return "", err
	}
	if err := writer.Close(); err != nil {
		return "", err
	}
	request, err := http.NewRequestWithContext(ctx, http.MethodPost,
		"https://api.cloudinary.com/v1_1/"+url.PathEscape(cloud)+"/"+resourceType+"/upload", &body)
	if err != nil {
		return "", err
	}
	request.Header.Set("Content-Type", writer.FormDataContentType())
	client := &http.Client{Timeout: 30 * time.Second}
	response, err := client.Do(request)
	if err != nil {
		return "", fmt.Errorf("Cloudinary upload provider error: %w", err)
	}
	defer response.Body.Close()
	var result struct {
		SecureURL string `json:"secure_url"`
		Error     struct {
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result); err != nil {
		return "", fmt.Errorf("Cloudinary upload provider error: HTTP %d", response.StatusCode)
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 || result.SecureURL == "" {
		if result.Error.Message != "" {
			return "", fmt.Errorf("Cloudinary upload provider error: %s", result.Error.Message)
		}
		return "", fmt.Errorf("Cloudinary upload provider error: HTTP %d", response.StatusCode)
	}
	return result.SecureURL, nil
}

func cloudinarySignature(params url.Values, secret string) string {
	keys := make([]string, 0, len(params))
	for key := range params {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	parts := make([]string, 0, len(keys))
	for _, key := range keys {
		parts = append(parts, key+"="+params.Get(key))
	}
	digest := sha1.Sum([]byte(strings.Join(parts, "&") + secret))
	return hex.EncodeToString(digest[:])
}

func (a *API) geocodeHotel(w http.ResponseWriter, r *http.Request, data map[string]any) bool {
	address, _ := data["address"].(string)
	if address == "" || (catalogValuePresent(data["latitude"]) && catalogValuePresent(data["longitude"])) {
		return true
	}
	key := os.Getenv("GOOGLE_MAPS_API_KEY")
	if key == "" {
		write(w, http.StatusServiceUnavailable, map[string]any{"success": false, "message": "Hotel geocoding requires GOOGLE_MAPS_API_KEY"})
		return false
	}
	endpoint := "https://maps.googleapis.com/maps/api/geocode/json?address=" + url.QueryEscape(address) + "&key=" + url.QueryEscape(key)
	request, err := http.NewRequestWithContext(r.Context(), http.MethodGet, endpoint, nil)
	if err != nil {
		write(w, http.StatusBadGateway, map[string]any{"success": false, "message": "Google Maps geocoding request failed"})
		return false
	}
	response, err := (&http.Client{Timeout: 10 * time.Second}).Do(request)
	if err != nil {
		write(w, http.StatusBadGateway, map[string]any{"success": false, "message": "Google Maps geocoding provider is unavailable"})
		return false
	}
	defer response.Body.Close()
	var result struct {
		Status  string `json:"status"`
		Results []struct {
			Geometry struct {
				Location struct {
					Latitude  float64 `json:"lat"`
					Longitude float64 `json:"lng"`
				} `json:"location"`
			} `json:"geometry"`
		} `json:"results"`
	}
	if response.StatusCode < 200 || response.StatusCode >= 300 ||
		json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&result) != nil ||
		result.Status != "OK" || len(result.Results) == 0 {
		write(w, http.StatusBadGateway, map[string]any{"success": false, "message": "Google Maps geocoding failed"})
		return false
	}
	data["latitude"] = result.Results[0].Geometry.Location.Latitude
	data["longitude"] = result.Results[0].Geometry.Location.Longitude
	return true
}

func catalogValuePresent(value any) bool {
	if value == nil {
		return false
	}
	if text, ok := value.(string); ok {
		return strings.TrimSpace(text) != ""
	}
	return true
}

func readCatalogRequest(w http.ResponseWriter, r *http.Request, allowed map[string]string, allowUploads bool) (map[string]any, map[string][]*multipart.FileHeader, bool) {
	data := make(map[string]any)
	uploads := make(map[string][]*multipart.FileHeader)
	if strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
		r.Body = http.MaxBytesReader(w, r.Body, catalogUploadLimit)
		if err := r.ParseMultipartForm(catalogUploadLimit); err != nil {
			write(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Invalid multipart form"})
			return nil, nil, false
		}
		if r.MultipartForm != nil {
			for field, values := range r.MultipartForm.Value {
				if _, ok := allowed[field]; ok && len(values) > 0 {
					data[field] = decodeCatalogValue(values[len(values)-1], allowed[field])
				}
			}
			for name, files := range r.MultipartForm.File {
				if len(files) == 0 {
					continue
				}
				if !allowUploads || (name != "featured_image" && name != "gallery_images") {
					write(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Unexpected file field"})
					return nil, nil, false
				}
				maxCount := 20
				if name == "featured_image" {
					maxCount = 1
				}
				if len(files) > maxCount {
					write(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Too many uploaded files"})
					return nil, nil, false
				}
				maxFileSize := boundedInt(os.Getenv("MAX_FILE_SIZE"), 10<<20, 1, cloudinaryResourceLimit)
				allowedTypes := strings.Split(envValue("ALLOWED_FILE_TYPES", "image/jpeg,image/png,image/webp,image/svg+xml,image/gif"), ",")
				for _, file := range files {
					if file.Size > int64(maxFileSize) || !containsTrimmed(allowedTypes, file.Header.Get("Content-Type")) {
						write(w, http.StatusBadRequest, map[string]any{"success": false, "message": "Unsupported or oversized image"})
						return nil, nil, false
					}
				}
				uploads[name] = files
			}
		}
		return data, uploads, true
	}
	if r.Body == nil || r.ContentLength == 0 {
		return data, uploads, true
	}
	if !decodeBody(w, r, &data) {
		return nil, nil, false
	}
	for key, value := range data {
		if kind, ok := allowed[key]; ok {
			data[key] = normalizeCatalogValue(value, kind)
		} else {
			delete(data, key)
		}
	}
	return data, uploads, true
}

func readCatalogBody(w http.ResponseWriter, r *http.Request, allowed map[string]string) (map[string]any, bool) {
	data := make(map[string]any)
	if !decodeBody(w, r, &data) {
		return nil, false
	}
	return filterCatalogFields(data, allowed), true
}

func readArbitraryCatalogBody(w http.ResponseWriter, r *http.Request) (map[string]any, bool) {
	data := make(map[string]any)
	if !decodeBody(w, r, &data) {
		return nil, false
	}
	for key, value := range data {
		data[key] = normalizeCatalogValue(value, "scalar")
	}
	return data, true
}

func filterCatalogFields(input map[string]any, allowed map[string]string) map[string]any {
	filtered := make(map[string]any)
	for key, value := range input {
		if kind, ok := allowed[key]; ok {
			filtered[key] = normalizeCatalogValue(value, kind)
		}
	}
	return filtered
}

func normalizeCatalogValue(value any, kind string) any {
	if kind == "json" {
		if value == nil {
			return nil
		}
		encoded, err := json.Marshal(value)
		if err == nil {
			return encoded
		}
	}
	if kind == "array" {
		switch typed := value.(type) {
		case []string:
			return typed
		case []any:
			result := make([]string, 0, len(typed))
			for _, item := range typed {
				result = append(result, fmt.Sprint(item))
			}
			return result
		case string:
			var values []string
			if json.Unmarshal([]byte(typed), &values) == nil {
				return values
			}
			if strings.TrimSpace(typed) == "" {
				return []string{}
			}
			return []string{typed}
		}
	}
	if kind == "scalar" {
		if number, ok := value.(float64); ok && number == float64(int64(number)) {
			return int64(number)
		}
	}
	return value
}

func decodeCatalogValue(value, kind string) any {
	if kind == "array" || kind == "json" {
		var decoded any
		if json.Unmarshal([]byte(value), &decoded) == nil {
			return normalizeCatalogValue(decoded, kind)
		}
		if kind == "array" && value != "" {
			return []string{value}
		}
		return nil
	}
	var decoded any
	if json.Unmarshal([]byte(value), &decoded) == nil {
		return normalizeCatalogValue(decoded, "scalar")
	}
	return value
}

func insertReturning(ctx context.Context, a *API, table string, data map[string]any, fields []string) (map[string]any, error) {
	return insertReturningWithExec(ctx, a, nil, table, data, fields)
}

func insertReturningTx(ctx context.Context, tx pgx.Tx, table string, data map[string]any, fields []string) (map[string]any, error) {
	return insertReturningWithExec(ctx, nil, tx, table, data, fields)
}

func insertReturningWithExec(ctx context.Context, a *API, tx pgx.Tx, table string, data map[string]any, fields []string) (map[string]any, error) {
	if len(fields) == 0 {
		fields = []string{"id"}
	}
	columns, placeholders, args := make([]string, len(fields)), make([]string, len(fields)), make([]any, len(fields))
	for index, field := range fields {
		columns[index] = field
		placeholders[index] = "$" + strconv.Itoa(index+1)
		args[index] = data[field]
	}
	query := "INSERT INTO " + table + " (" + strings.Join(columns, ",") + ") VALUES (" + strings.Join(placeholders, ",") + ") RETURNING *"
	if tx != nil {
		return queryOneMapTx(ctx, tx, query, args...)
	}
	return a.queryOneMap(ctx, query, args...)
}

func queryOneMapTx(ctx context.Context, tx pgx.Tx, query string, args ...any) (map[string]any, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	if !rows.Next() {
		return nil, rows.Err()
	}
	fields := rows.FieldDescriptions()
	values, err := rows.Values()
	if err != nil {
		return nil, err
	}
	result := make(map[string]any, len(fields))
	for i, field := range fields {
		value := values[i]
		if raw, ok := value.([]byte); ok && (field.DataTypeOID == 114 || field.DataTypeOID == 3802) {
			value = json.RawMessage(raw)
		}
		result[string(field.Name)] = value
	}
	return result, nil
}

func updateReturning(ctx context.Context, a *API, table, id string, data map[string]any) (map[string]any, error) {
	return updateReturningWithWhere(ctx, a, table, id, "", "", data)
}

func updateChildReturning(ctx context.Context, a *API, table, id, parentColumn, parentID string, data map[string]any) (map[string]any, error) {
	return updateReturningWithWhere(ctx, a, table, id, parentColumn, parentID, data)
}

func updateReturningWithWhere(ctx context.Context, a *API, table, id, parentColumn, parentID string, data map[string]any) (map[string]any, error) {
	fields := sortedKeys(data)
	if len(fields) == 0 {
		return a.queryOneMap(ctx, "SELECT * FROM "+table+" WHERE id=$1", id)
	}
	sets, args := make([]string, len(fields)), make([]any, 0, len(fields)+2)
	for index, field := range fields {
		sets[index] = field + "=$" + strconv.Itoa(index+1)
		args = append(args, data[field])
	}
	args = append(args, id)
	where := "id=$" + strconv.Itoa(len(args))
	if parentColumn != "" {
		args = append(args, parentID)
		where += " AND " + parentColumn + "=$" + strconv.Itoa(len(args))
	}
	return a.queryOneMap(ctx, "UPDATE "+table+" SET "+strings.Join(sets, ",")+",updated_at=CURRENT_TIMESTAMP WHERE "+where+" RETURNING *", args...)
}

func sortedKeys(data map[string]any) []string {
	keys := make([]string, 0, len(data))
	for key := range data {
		keys = append(keys, key)
	}
	sort.Strings(keys)
	return keys
}

func dataWithout(data map[string]any, excluded string) map[string]any {
	result := make(map[string]any, len(data)-1)
	for key, value := range data {
		if key != excluded {
			result[key] = value
		}
	}
	return result
}

func readStringArray(value any) []string {
	switch typed := value.(type) {
	case []string:
		return typed
	case []any:
		values := make([]string, 0, len(typed))
		for _, item := range typed {
			if text, ok := item.(string); ok {
				values = append(values, text)
			}
		}
		return values
	case string:
		var values []string
		_ = json.Unmarshal([]byte(typed), &values)
		return values
	case []byte:
		var values []string
		_ = json.Unmarshal(typed, &values)
		return values
	}
	return []string{}
}

func catalogSlug(value string) string {
	value = strings.ToLower(strings.TrimSpace(value))
	var result strings.Builder
	dash := false
	for _, char := range value {
		switch {
		case char >= 'a' && char <= 'z', char >= '0' && char <= '9':
			result.WriteRune(char)
			dash = false
		case char == ' ' || char == '-' || char == '_':
			if result.Len() > 0 && !dash {
				result.WriteByte('-')
				dash = true
			}
		}
	}
	return strings.Trim(result.String(), "-")
}

func catalogNotFound(w http.ResponseWriter, message string) {
	write(w, http.StatusNotFound, map[string]any{"status": "error", "message": message})
}
