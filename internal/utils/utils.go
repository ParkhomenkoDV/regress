package utils

// isSimple возвращает значение и флаг простоты типа.
func isSimple(v any) (any, bool) {
	switch v.(type) {
	case int, int8, int16, int32, int64,
		uint, uint8, uint16, uint32, uint64,
		float32, float64,
		string,
		bool,
		nil:
		return v, true
	default:
		return nil, false
	}
}

// IsMap проверяет, является ли значение картой
func IsMap(v any) bool {
	_, ok := v.(map[string]any)
	return ok
}

// IsSlice проверяет, является ли значение срезом/массивом
func IsSlice(v any) bool {
	_, ok := v.([]any)
	return ok
}

// IsSimpleSlice проверяет, содержит ли срез только простые типы
func IsSimpleSlice(slice []any) bool {
	for _, v := range slice {
		switch v.(type) {
		case int, int8, int16, int32, int64,
			uint, uint8, uint16, uint32, uint64,
			float32, float64,
			string,
			bool,
			nil:
		// Простой тип - продолжаем проверку
		default: // Нашли сложный тип
			return false
		}
	}
	return true
}

// IsEqualSimpleSlices за один проход определяет, состоят ли оба среза из простых типов и равне ли один другому.
func IsEqualSimpleSlices(a, b []any) (equal, simple bool) {
	if a == nil || b == nil {
		return a == nil && b == nil, true
	}
	simple = true
	if len(a) != len(b) {
		return false, true
	}
	for i := range a {
		if a[i] != b[i] {
			av, aSimple := isSimple(a[i])
			bv, bSimple := isSimple(b[i])
			if !aSimple || !bSimple {
				simple = false
				continue
			}
			if av != bv {
				return false, simple
			}
		}
	}
	return true, simple
}

// IsEqual проверяет равенство двух значений без использования reflect.DeepEqual
func IsEqual(a, b any) bool {
	// Проверяем указатели
	if a == nil && b == nil {
		return true
	} else if a == nil || b == nil {
		return false
	}

	// Проверяем простые типы
	switch aVal := a.(type) {
	case string:
		if bVal, ok := b.(string); ok {
			return aVal == bVal
		}
		return false
	case bool:
		if bVal, ok := b.(bool); ok {
			return aVal == bVal
		}
		return false
	case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
		switch b.(type) {
		case int, int8, int16, int32, int64, uint, uint8, uint16, uint32, uint64, float32, float64:
			// Для чисел используем форматирование в строку для сравнения
			return isNumbersEqual(a, b) // fmt.Sprintf("%v", a) == fmt.Sprintf("%v", b)
		default:
			return false
		}
	case []any:
		if bVal, ok := b.([]any); ok {
			if len(aVal) != len(bVal) {
				return false
			}
			for i := range aVal {
				if !IsEqual(aVal[i], bVal[i]) {
					return false
				}
			}
			return true
		}
		return false
	case map[string]any:
		if bVal, ok := b.(map[string]any); ok {
			if len(aVal) != len(bVal) {
				return false
			}
			for key := range aVal {
				if !IsEqual(aVal[key], bVal[key]) {
					return false
				}
			}
			return true
		}
		return false
	default: // Для остальных типов используем строгое сравнение
		return a == b
	}
}

// isNumbersEqual сравнивает два числа любого численного типа.
func isNumbersEqual(a, b any) bool {
	switch aVal := a.(type) {
	case int:
		switch bVal := b.(type) {
		case int:
			return aVal == bVal
		case int8:
			return int64(aVal) == int64(bVal)
		case int16:
			return int64(aVal) == int64(bVal)
		case int32:
			return int64(aVal) == int64(bVal)
		case int64:
			return int64(aVal) == bVal
		case uint:
			return uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return aVal >= 0 && uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case int8:
		switch bVal := b.(type) {
		case int:
			return int64(aVal) == int64(bVal)
		case int8:
			return aVal == bVal
		case int16:
			return int64(aVal) == int64(bVal)
		case int32:
			return int64(aVal) == int64(bVal)
		case int64:
			return int64(aVal) == bVal
		case uint:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return aVal >= 0 && uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case int16:
		switch bVal := b.(type) {
		case int:
			return int64(aVal) == int64(bVal)
		case int8:
			return int64(aVal) == int64(bVal)
		case int16:
			return aVal == bVal
		case int32:
			return int64(aVal) == int64(bVal)
		case int64:
			return int64(aVal) == bVal
		case uint:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return aVal >= 0 && uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case int32:
		switch bVal := b.(type) {
		case int:
			return int64(aVal) == int64(bVal)
		case int8:
			return int64(aVal) == int64(bVal)
		case int16:
			return int64(aVal) == int64(bVal)
		case int32:
			return aVal == bVal
		case int64:
			return int64(aVal) == bVal
		case uint:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return aVal >= 0 && uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case int64:
		switch bVal := b.(type) {
		case int:
			return aVal == int64(bVal)
		case int8:
			return aVal == int64(bVal)
		case int16:
			return aVal == int64(bVal)
		case int32:
			return aVal == int64(bVal)
		case int64:
			return aVal == bVal
		case uint:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint8:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint16:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint32:
			return aVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint64:
			return aVal >= 0 && uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case uint:
		switch bVal := b.(type) {
		case int:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int8:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int16:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int32:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int64:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint:
			return aVal == uint(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case uint8:
		switch bVal := b.(type) {
		case int:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int8:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int16:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int32:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int64:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint:
			return uint64(aVal) == uint64(bVal)
		case uint8:
			return aVal == bVal
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case uint16:
		switch bVal := b.(type) {
		case int:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int8:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int16:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int32:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int64:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint:
			return uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return aVal == bVal
		case uint32:
			return uint64(aVal) == uint64(bVal)
		case uint64:
			return uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case uint32:
		switch bVal := b.(type) {
		case int:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int8:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int16:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int32:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case int64:
			return bVal >= 0 && uint64(aVal) == uint64(bVal)
		case uint:
			return uint64(aVal) == uint64(bVal)
		case uint8:
			return uint64(aVal) == uint64(bVal)
		case uint16:
			return uint64(aVal) == uint64(bVal)
		case uint32:
			return aVal == bVal
		case uint64:
			return uint64(aVal) == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case uint64:
		switch bVal := b.(type) {
		case int:
			return bVal >= 0 && aVal == uint64(bVal)
		case int8:
			return bVal >= 0 && aVal == uint64(bVal)
		case int16:
			return bVal >= 0 && aVal == uint64(bVal)
		case int32:
			return bVal >= 0 && aVal == uint64(bVal)
		case int64:
			return bVal >= 0 && aVal == uint64(bVal)
		case uint:
			return aVal == uint64(bVal)
		case uint8:
			return aVal == uint64(bVal)
		case uint16:
			return aVal == uint64(bVal)
		case uint32:
			return aVal == uint64(bVal)
		case uint64:
			return aVal == bVal
		case float32:
			return float64(aVal) == float64(bVal)
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case float32:
		switch bVal := b.(type) {
		case int:
			return float64(aVal) == float64(bVal)
		case int8:
			return float64(aVal) == float64(bVal)
		case int16:
			return float64(aVal) == float64(bVal)
		case int32:
			return float64(aVal) == float64(bVal)
		case int64:
			return float64(aVal) == float64(bVal)
		case uint:
			return float64(aVal) == float64(bVal)
		case uint8:
			return float64(aVal) == float64(bVal)
		case uint16:
			return float64(aVal) == float64(bVal)
		case uint32:
			return float64(aVal) == float64(bVal)
		case uint64:
			return float64(aVal) == float64(bVal)
		case float32:
			return aVal == bVal
		case float64:
			return float64(aVal) == bVal
		default:
			return false
		}
	case float64:
		switch bVal := b.(type) {
		case int:
			return aVal == float64(bVal)
		case int8:
			return aVal == float64(bVal)
		case int16:
			return aVal == float64(bVal)
		case int32:
			return aVal == float64(bVal)
		case int64:
			return aVal == float64(bVal)
		case uint:
			return aVal == float64(bVal)
		case uint8:
			return aVal == float64(bVal)
		case uint16:
			return aVal == float64(bVal)
		case uint32:
			return aVal == float64(bVal)
		case uint64:
			return aVal == float64(bVal)
		case float32:
			return float64(bVal) == aVal
		case float64:
			return aVal == bVal
		default:
			return false
		}
	default:
		return false
	}
}
