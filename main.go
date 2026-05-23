package main

import (
	"errors"
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
)

// Validate проверяет поля структуры на основе тегов validate.
func Validate(v any) error {
	val := reflect.ValueOf(v)
	typ := reflect.TypeOf(v)

	// Если передали указатель на структуру, разыменовываем его
	if val.Kind() == reflect.Ptr {
		val = val.Elem()
		typ = typ.Elem()
	}

	// Валидируем только структуры
	if val.Kind() != reflect.Struct {
		return errors.New("validate: input value must be a struct")
	}

	// Обходим все поля структуры
	for i := 0; i < val.NumField(); i++ {
		fieldVal := val.Field(i)
		fieldType := typ.Field(i)

		// Извлекаем значение тега "validate"
		tag := fieldType.Tag.Get("validate")
		if tag == "" {
			continue // Если тега нет, пропускаем поле
		}

		// Разделяем правила, если их несколько (например, "min=18;max=65")
		rules := strings.Split(tag, ";")

		for _, rule := range rules {
			rule = strings.TrimSpace(rule)
			if rule == "" {
				continue
			}

			// Разделяем имя правила и его значение (например, "min" и "3")
			parts := strings.SplitN(rule, "=", 2)
			if len(parts) != 2 {
				return fmt.Errorf("invalid tag format in field %s: %s", fieldType.Name, rule)
			}

			ruleName := parts[0]
			ruleValue := parts[1]

			// Выполняем проверку в зависимости от правила
			switch ruleName {
			case "min":
				minVal, err := strconv.Atoi(ruleValue)
				if err != nil {
					return fmt.Errorf("invalid min value in field %s: %s", fieldType.Name, ruleValue)
				}

				switch fieldVal.Kind() {
				case reflect.String:
					// Считаем длину в рунах, чтобы корректно работало с кириллицей
					strLen := len([]rune(fieldVal.String()))
					if strLen < minVal {
						return fmt.Errorf("field %s is too short: min length is %d", fieldType.Name, minVal)
					}
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if fieldVal.Int() < int64(minVal) {
						return fmt.Errorf("field %s is too small: min value is %d", fieldType.Name, minVal)
					}
				}

			case "max":
				maxVal, err := strconv.Atoi(ruleValue)
				if err != nil {
					return fmt.Errorf("invalid max value in field %s: %s", fieldType.Name, ruleValue)
				}

				switch fieldVal.Kind() {
				case reflect.String:
					// Считаем длину в рунах
					strLen := len([]rune(fieldVal.String()))
					if strLen > maxVal {
						return fmt.Errorf("field %s is too long: max length is %d", fieldType.Name, maxVal)
					}
				case reflect.Int, reflect.Int8, reflect.Int16, reflect.Int32, reflect.Int64:
					if fieldVal.Int() > int64(maxVal) {
						return fmt.Errorf("field %s is too big: max value is %d", fieldType.Name, maxVal)
					}
				}

			case "regexp":
				if fieldVal.Kind() == reflect.String {
					matched, err := regexp.MatchString(ruleValue, fieldVal.String())
					if err != nil {
						return fmt.Errorf("invalid regexp pattern in field %s: %s", fieldType.Name, ruleValue)
					}
					if !matched {
						return fmt.Errorf("field %s does not match the required pattern", fieldType.Name)
					}
				}
			}
		}
	}

	return nil // Все проверки пройдены
}

type User struct {
	Name  string `validate:"min=3"`
	Age   int    `validate:"min=18;max=65"`
	Email string `validate:"regexp=^[a-zA-Z0-9._%+-]+@[a-zA-Z0-9.-]+\\.[a-zA-Z]{2,}$"`
}

func main() {
	// Тест 1: Имя слишком короткое ("Ив" — 2 руны, а нужно min=3)
	if err := Validate(User{Name: "Ив", Age: 18, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	} else {
		fmt.Println("Test 1 passed")
	}

	// Тест 2: Возраст слишком большой (70 > 65)
	if err := Validate(User{Name: "Иван", Age: 70, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	} else {
		fmt.Println("Test 2 passed")
	}

	// Тест 3: Некорректный формат email
	if err := Validate(User{Name: "Иван", Age: 35, Email: "invalid email"}); err != nil {
		fmt.Println("Validation error:", err)
	} else {
		fmt.Println("Test 3 passed")
	}

	// Тест 4: Все данные валидны
	if err := Validate(User{Name: "Иван", Age: 35, Email: "test@example.com"}); err != nil {
		fmt.Println("Validation error:", err)
	} else {
		fmt.Println("Test 4: All values are valid!")
	}
}
