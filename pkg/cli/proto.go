package cli

import (
	"fmt"
	"strconv"
	"strings"

	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/reflect/protoreflect"
)

// MapKeyValueArgsToProto maps CLI arguments in key=value format to proto message fields
// args[0] is typically the entity name, remaining args should be in key=value format
func MapKeyValueArgsToProto(msg proto.Message, args []string) error {
	reflection := msg.ProtoReflect()
	descriptor := reflection.Descriptor()

	// Parse key=value pairs starting from args[1]
	for i := 0; i < len(args); i++ {
		arg := args[i]

		// Split by first '=' only
		parts := strings.SplitN(arg, "=", 2)
		if len(parts) != 2 {
			return fmt.Errorf("invalid argument format '%s', expected key=value", arg)
		}

		key := parts[0]
		value := parts[1]

		// Find field by name (case-insensitive)
		var field protoreflect.FieldDescriptor
		for j := 0; j < descriptor.Fields().Len(); j++ {
			f := descriptor.Fields().Get(j)
			if strings.EqualFold(string(f.Name()), key) {
				field = f
				break
			}
		}

		if field == nil {
			return fmt.Errorf("unknown field: %s", key)
		}

		if err := setFieldValue(reflection, field, value); err != nil {
			return fmt.Errorf("failed to set field %s: %w", key, err)
		}
	}

	return nil
}

// setFieldValue converts string argument to appropriate field type and sets it
func setFieldValue(msg protoreflect.Message, field protoreflect.FieldDescriptor, value string) error {
	// Handle repeated fields (lists)
	if field.IsList() {
		return setRepeatedFieldValue(msg, field, value)
	}

	// Handle scalar fields
	switch field.Kind() {
	case protoreflect.StringKind:
		msg.Set(field, protoreflect.ValueOfString(value))

	case protoreflect.Int32Kind:
		val, err := strconv.ParseInt(value, 10, 32)
		if err != nil {
			return fmt.Errorf("invalid int32 value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfInt32(int32(val)))

	case protoreflect.Int64Kind:
		val, err := strconv.ParseInt(value, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid int64 value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfInt64(val))

	case protoreflect.Uint32Kind:
		val, err := strconv.ParseUint(value, 10, 32)
		if err != nil {
			return fmt.Errorf("invalid uint32 value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfUint32(uint32(val)))

	case protoreflect.Uint64Kind:
		val, err := strconv.ParseUint(value, 10, 64)
		if err != nil {
			return fmt.Errorf("invalid uint64 value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfUint64(val))

	case protoreflect.BoolKind:
		val, err := strconv.ParseBool(value)
		if err != nil {
			return fmt.Errorf("invalid bool value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfBool(val))

	case protoreflect.FloatKind:
		val, err := strconv.ParseFloat(value, 32)
		if err != nil {
			return fmt.Errorf("invalid float value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfFloat32(float32(val)))

	case protoreflect.DoubleKind:
		val, err := strconv.ParseFloat(value, 64)
		if err != nil {
			return fmt.Errorf("invalid double value: %w", err)
		}
		msg.Set(field, protoreflect.ValueOfFloat64(val))

	default:
		return fmt.Errorf("unsupported field type: %s", field.Kind())
	}

	return nil
}

// setRepeatedFieldValue handles repeated/list fields by splitting comma-separated values
func setRepeatedFieldValue(msg protoreflect.Message, field protoreflect.FieldDescriptor, value string) error {
	// Split comma-separated values
	values := strings.Split(value, ",")
	list := msg.Mutable(field).List()

	for _, v := range values {
		v = strings.TrimSpace(v) // Remove whitespace
		if v == "" {
			continue // Skip empty values
		}

		var elem protoreflect.Value
		var err error

		switch field.Kind() {
		case protoreflect.StringKind:
			elem = protoreflect.ValueOfString(v)

		case protoreflect.Int32Kind:
			val, err := strconv.ParseInt(v, 10, 32)
			if err != nil {
				return fmt.Errorf("invalid int32 value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfInt32(int32(val))

		case protoreflect.Int64Kind:
			val, err := strconv.ParseInt(v, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid int64 value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfInt64(val)

		case protoreflect.Uint32Kind:
			val, err := strconv.ParseUint(v, 10, 32)
			if err != nil {
				return fmt.Errorf("invalid uint32 value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfUint32(uint32(val))

		case protoreflect.Uint64Kind:
			val, err := strconv.ParseUint(v, 10, 64)
			if err != nil {
				return fmt.Errorf("invalid uint64 value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfUint64(val)

		case protoreflect.BoolKind:
			val, err := strconv.ParseBool(v)
			if err != nil {
				return fmt.Errorf("invalid bool value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfBool(val)

		case protoreflect.FloatKind:
			val, err := strconv.ParseFloat(v, 32)
			if err != nil {
				return fmt.Errorf("invalid float value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfFloat32(float32(val))

		case protoreflect.DoubleKind:
			val, err := strconv.ParseFloat(v, 64)
			if err != nil {
				return fmt.Errorf("invalid double value '%s': %w", v, err)
			}
			elem = protoreflect.ValueOfFloat64(val)

		default:
			return fmt.Errorf("unsupported repeated field type: %s", field.Kind())
		}

		if err != nil {
			return err
		}

		list.Append(elem)
	}

	return nil
}
