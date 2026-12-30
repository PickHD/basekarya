package utils

import (
	"fmt"
	"net/http"
	"reflect"
	"strings"
	"unicode"

	"github.com/go-playground/validator/v10"
	"github.com/labstack/echo/v4"
)

type CustomValidator struct {
	Validator *validator.Validate
}

type ErrorResponse struct {
	Field   string `json:"field"`
	Message string `json:"message"`
}

func (cv *CustomValidator) Validate(i interface{}) error {
	if err := cv.Validator.Struct(i); err != nil {
		var errors []ErrorResponse

		for _, err := range err.(validator.ValidationErrors) {
			errors = append(errors, ErrorResponse{
				Field:   err.Field(),
				Message: validationMessage(err),
			})
		}

		return echo.NewHTTPError(http.StatusBadRequest, map[string]interface{}{
			"message": "Validation failed",
			"errors":  errors,
		})
	}
	return nil
}

func validationMessage(err validator.FieldError) string {
	label := fieldLabel(err.Field())
	switch err.Tag() {
	case "required":
		return label + " wajib diisi"
	case "email":
		return "Format email tidak valid"
	case "min", "gte":
		return fmt.Sprintf("%s minimal %s%s", label, err.Param(), unit(err.Kind()))
	case "max", "lte":
		return fmt.Sprintf("%s maksimal %s%s", label, err.Param(), unit(err.Kind()))
	case "gt":
		return fmt.Sprintf("%s harus lebih dari %s", label, err.Param())
	case "len":
		return fmt.Sprintf("%s harus %s%s", label, err.Param(), unit(err.Kind()))
	case "numeric":
		return label + " hanya boleh berisi angka"
	case "eqfield":
		return fmt.Sprintf("%s harus sama dengan %s", label, otherFieldLabel(err.Param()))
	case "nefield":
		return fmt.Sprintf("%s tidak boleh sama dengan %s", label, otherFieldLabel(err.Param()))
	case "gtefield":
		return fmt.Sprintf("%s tidak boleh sebelum %s", label, otherFieldLabel(err.Param()))
	default:
		return label + " tidak valid"
	}
}

// unit says what a limit counts. The limit of a number is its value.
func unit(kind reflect.Kind) string {
	switch kind {
	case reflect.String:
		return " karakter"
	case reflect.Slice, reflect.Map, reflect.Array:
		return " pilihan"
	default:
		return ""
	}
}

var fieldLabels = map[string]string{
	"action":               "Aksi",
	"address":              "Alamat",
	"admin_email":          "Email admin",
	"admin_name":           "Nama admin",
	"amount":               "Jumlah",
	"annual_amount":        "Jumlah per tahun",
	"asset_category_id":    "Kategori aset",
	"asset_id":             "Aset",
	"bank_account_holder":  "Nama pemilik rekening",
	"bank_account_number":  "Nomor rekening",
	"bank_name":            "Nama bank",
	"base_salary":          "Gaji pokok",
	"body":                 "Isi",
	"bracket_number":       "Nomor lapisan",
	"category":             "Kategori",
	"code":                 "Kode",
	"company_name":         "Nama perusahaan",
	"confirm_password":     "Konfirmasi password",
	"contract_type":        "Jenis kontrak",
	"date":                 "Tanggal",
	"department_id":        "Departemen",
	"dependents_count":     "Jumlah tanggungan",
	"description":          "Deskripsi",
	"effective_from":       "Tanggal mulai berlaku",
	"effective_year":       "Tahun berlaku",
	"email":                "Email",
	"employee_id":          "Karyawan",
	"employee_rate":        "Tarif karyawan",
	"employer_rate":        "Tarif perusahaan",
	"employment_type":      "Jenis pekerjaan",
	"end_date":             "Tanggal selesai",
	"end_time":             "Jam selesai",
	"file":                 "File",
	"finance_category_id":  "Kategori keuangan",
	"from_month":           "Bulan awal",
	"full_name":            "Nama lengkap",
	"image_base64":         "Foto",
	"installment_amount":   "Jumlah cicilan",
	"latitude":             "Lokasi",
	"leave_type_id":        "Jenis cuti",
	"longitude":            "Lokasi",
	"marital_status":       "Status perkawinan",
	"max_salary_cap":       "Batas maksimal gaji",
	"min_monthly_salary":   "Gaji minimal per bulan",
	"month":                "Bulan",
	"name":                 "Nama",
	"new_hire_email":       "Email karyawan baru",
	"new_hire_name":        "Nama karyawan baru",
	"new_password":         "Password baru",
	"nik":                  "NIK",
	"notes":                "Catatan",
	"npwp":                 "NPWP",
	"old_password":         "Password lama",
	"password":             "Password",
	"pension_contribution": "Iuran pensiun",
	"permission_ids":       "Hak akses",
	"phone_number":         "Nomor telepon",
	"plan_slug":            "Paket langganan",
	"position":             "Jabatan",
	"pph21_amount":         "PPh 21",
	"priority":             "Prioritas",
	"purpose":              "Keperluan",
	"quantity":             "Jumlah",
	"rate":                 "Tarif",
	"reason":               "Alasan",
	"reference_number":     "Nomor referensi",
	"rejection_reason":     "Alasan penolakan",
	"role_id":              "Role",
	"shift_id":             "Shift",
	"stage":                "Tahap",
	"start_date":           "Tanggal mulai",
	"start_time":           "Jam mulai",
	"status":               "Status",
	"subscription_status":  "Status langganan",
	"task_name":            "Nama tugas",
	"tasks":                "Tugas",
	"taxable_gross":        "Penghasilan bruto",
	"title":                "Judul",
	"total_amount":         "Jumlah total",
	"transaction_date":     "Tanggal transaksi",
	"type":                 "Jenis",
	"until_month":          "Bulan akhir",
	"username":             "Username",
	"year":                 "Tahun",
}

func fieldLabel(field string) string {
	if label, ok := fieldLabels[field]; ok {
		return label
	}
	return strings.ReplaceAll(field, "_", " ")
}

// otherFieldLabel names a field in the middle of a sentence. Rules refer to it by its Go name.
func otherFieldLabel(goName string) string {
	var field strings.Builder
	for i, r := range goName {
		if unicode.IsUpper(r) && i > 0 {
			field.WriteByte('_')
		}
		field.WriteRune(unicode.ToLower(r))
	}
	label := fieldLabel(field.String())
	return strings.ToLower(label[:1]) + label[1:]
}

func NewValidator() *CustomValidator {
	v := validator.New()
	// messages use the name in the request, not the Go name
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		for _, tag := range []string{"json", "form", "query", "param"} {
			if name, _, _ := strings.Cut(field.Tag.Get(tag), ","); name != "" && name != "-" {
				return name
			}
		}
		return field.Name
	})
	return &CustomValidator{Validator: v}
}
