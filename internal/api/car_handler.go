package api

import (
	"encoding/json"
	"net/http"
	"strconv"

	"car-assistant/internal/model"
)

func CarInforHandler(w http.ResponseWriter, r *http.Request) {
	queryParams := r.URL.Query()
	brand := queryParams.Get("brand")
	if brand == "" {
		http.Error(w, "Brand is required", http.StatusBadRequest)
		return
	}
	carModel := queryParams.Get("model")
	if carModel == "" {
		http.Error(w, "Model is required", http.StatusBadRequest)
		return
	}
	year := queryParams.Get("year")
	if year == "" {
		http.Error(w, "Year is required", http.StatusBadRequest)
		return
	}
	yearInt64, err := strconv.ParseInt(year, 10, 64)
	if err != nil {
		http.Error(w, "Year is invalid", http.StatusBadRequest)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	// Tạo response mẫu
	// có thể dùng year, err := strconv.Atoi(yearString) để parse string to int
	// hoặc year, err := strconv.ParseInt(yearString, 10, 64) để parse string to int64
	// hoặc year, err := strconv.ParseUint(yearString, 10, 64) để parse string to uint64
	car := model.Car{
		Brand: brand,
		Model: carModel,
		Year:  int(yearInt64),
	}
	model.WriteResponse(w, true, "Get car information success", car, http.StatusOK, nil)
}

func SaveCarHandler(w http.ResponseWriter, r *http.Request) {
	// 1. Kiểm tra HTTP Method đầu tiên
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	// 2. Giới hạn kích thước Body nhận vào
	r.Body = http.MaxBytesReader(w, r.Body, 1048576)
	defer r.Body.Close()
	// 3. Decode Body vào con trỏ &car
	var car model.Car
	if err := json.NewDecoder(r.Body).Decode(&car); err != nil {
		model.WriteResponse(w, false, "Invalid request", nil, http.StatusBadRequest, &model.ApplicationError{Errors: []model.ErrorDetail{model.ErrorDetail{Code: "INVALID_REQUEST", Message: "Invalid request", Field: ""}}})
		return
	}
	// 4. Validate data
	if errs := car.Validate(); len(errs) > 0 {
		model.WriteResponse(w, false, "Invalid request", nil, http.StatusBadRequest, &model.ApplicationError{Errors: errs})
		return
	}
	// 5. Tạo response sau khi đã có dữ liệu car
	model.WriteResponse(w, true, "Save car information success", car, http.StatusOK, nil)
}
