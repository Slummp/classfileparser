package classfileparser

import (
	"bytes"
	"encoding/binary"
	"fmt"
	"io"
)

// Attribute represents a generic attribute found in a JVM class file.
type Attribute interface{}

// Code holds the bytecode and the method metadata.
type Code struct {
	MaxStack       uint16
	MaxLocals      uint16
	Code           []interface{}
	ExceptionTable []ExceptionTableEntry
	Attributes     []Attribute
}

// ConstantValue is the attribute for a constant field.
type ConstantValue struct {
	ConstantValueIndex uint16
}

// Deprecated marks a method as obsolete.
type Deprecated struct{}

// Exceptions lists the checked exceptions thrown by a method.
type Exceptions struct {
	NumberOfExceptions  uint16
	ExceptionIndexTable []uint16
}

// InnerClasses stores information about nested classes.
type InnerClasses struct {
	NumberOfClasses uint16
	InnerClassInfo  []InnerClassInfo
}

// LineNumberTable links source lines to bytecode positions.
type LineNumberTable struct {
	LineNumberTableLength uint16
	LineNumberTable       []LineNumberTableEntry
}

// LocalVariableTable stores information about local variables.
type LocalVariableTable struct {
	LocalVariableTableLength uint16
	LocalVariableTable       []LocalVariableEntry
}

// LocalVariableTypeTable stores generic type information for local variables.
type LocalVariableTypeTable struct {
	LocalVariableTypeTableLength uint16
	LocalVariableTypeTable       []LocalVariableTypeEntry
}

// MethodParameters lists information about the method parameters.
type MethodParameters struct {
	MethodParametersCount uint16
	MethodParameters      []MethodParameter
}

// RuntimeVisibleAnnotations contains runtime-visible annotations.
type RuntimeVisibleAnnotations struct {
	NumAnnotations uint16
	Annotations    []Annotation
}

// RuntimeInvisibleAnnotations contains runtime-invisible annotations.
type RuntimeInvisibleAnnotations struct {
	NumAnnotations uint16
	Annotations    []Annotation
}

// RuntimeVisibleParameterAnnotations stores runtime-visible parameter annotations.
type RuntimeVisibleParameterAnnotations struct {
	NumParameters        uint16
	ParameterAnnotations []ParameterAnnotation
}

// RuntimeInvisibleParameterAnnotations stores runtime-invisible parameter annotations.
type RuntimeInvisibleParameterAnnotations struct {
	NumParameters        uint16
	ParameterAnnotations []ParameterAnnotation
}

// RuntimeVisibleTypeAnnotations contains runtime-visible type annotations.
type RuntimeVisibleTypeAnnotations struct {
	NumAnnotations uint16
	Annotations    []TypeAnnotation
}

// RuntimeInvisibleTypeAnnotations contains runtime-invisible type annotations.
type RuntimeInvisibleTypeAnnotations struct {
	NumAnnotations uint16
	Annotations    []TypeAnnotation
}

// AnnotationDefault holds the default value of an annotation interface
// element.
type AnnotationDefault struct {
	DefaultValue ElementValue
}

// SourceFile holds the source file name.
type SourceFile struct {
	SourcefileIndex uint16
}

// SourceDebugExtension holds source debugging data.
type SourceDebugExtension struct {
	DebugExtension []byte
}

// Signature stores the signature of a class, method, or field.
type Signature string

// StackMapTable stores stack and local variable verification data.
type StackMapTable struct {
	NumberOfEntries uint16
	Entries         []StackMapFrame
}

// Synthetic marks an element as synthetic.
type Synthetic struct{}

// EnclosingMethod records the enclosing method.
type EnclosingMethod struct {
	ClassIndex  uint16
	MethodIndex uint16
}

// BootstrapMethods lists bootstrap methods.
type BootstrapMethods struct {
	NumBootstrapMethods uint16
	BootstrapMethods    []BootstrapMethod
}

// ModuleInfo stores module metadata.
type ModuleInfo struct {
	NameIndex    uint16
	Flags        uint16
	VersionIndex uint16
	Requires     []ModuleRequire
	Exports      []ModuleExport
	Opens        []ModuleOpen
	Uses         []uint16
	Provides     []ModuleProvide
}

// ModulePackages stores the packages declared in a module.
type ModulePackages struct {
	NumberOfPackages uint16
	PackageIndex     []uint16
}

// ModuleMainClass stores the main class of a module.
type ModuleMainClass struct {
	MainClassIndex uint16
}

// NestHost stores the host class.
type NestHost struct {
	HostClassIndex uint16
}

// NestMembers lists the member classes.
type NestMembers struct {
	NumberOfMembers uint16
	ClassIndex      []uint16
}

// PermittedSubclasses lists the permitted subclasses.
type PermittedSubclasses struct {
	NumberOfSubclasses uint16
	SubclassIndex      []uint16
}

// Record describes the components of a record class.
type Record struct {
	ComponentsCount uint16
	Components      []RecordComponent
}

// ExceptionTableEntry describes the additional entries needed for attributes.
type ExceptionTableEntry struct {
	StartPc   uint16
	EndPc     uint16
	HandlerPc uint16
	CatchType uint16
}

// InnerClassInfo describes an InnerClasses entry.
type InnerClassInfo struct {
	InnerClassIndex       uint16
	OuterClassIndex       uint16
	InnerNameIndex        uint16
	InnerClassAccessFlags uint16
}

// LineNumberTableEntry links a bytecode position to a source line.
type LineNumberTableEntry struct {
	StartPc    uint16
	LineNumber uint16
}

// LocalVariableEntry details a local variable in the dedicated table.
type LocalVariableEntry struct {
	StartPc        uint16
	Length         uint16
	NameIndex      uint16
	SignatureIndex uint16
	Index          uint16
}

// LocalVariableTypeEntry specifies the generic type of a local variable.
type LocalVariableTypeEntry struct {
	StartPc        uint16
	Length         uint16
	NameIndex      uint16
	SignatureIndex uint16
	Index          uint16
}

// MethodParameter describes a method parameter.
type MethodParameter struct {
	NameIndex   uint16
	AccessFlags uint16
}

// Annotation represents a JVM annotation.
type Annotation struct {
	TypeIndex            uint16
	NumElementValuePairs uint16
	ElementValuePairs    []ElementValuePair
}

// ParameterAnnotation groups the annotations of a method parameter.
type ParameterAnnotation struct {
	NumAnnotations uint16
	Annotations    []Annotation
}

// ElementValuePair associates an element name with an annotation value.
type ElementValuePair struct {
	ElementNameIndex uint16
	Value            ElementValue
}

// ElementValue holds an annotation value. Tag tells which field is set:
//   - B, C, D, F, I, J, S, Z and s: Value, the constant pool index of the
//     constant;
//   - c: Value, the constant pool index of the class descriptor;
//   - e: EnumValue;
//   - @: AnnotationValue;
//   - [: ArrayValue.
type ElementValue struct {
	Tag             uint8
	Value           uint16
	EnumValue       EnumConstValue
	AnnotationValue *Annotation
	ArrayValue      ArrayValue
}

// TypeAnnotation represents an annotation on a type: TargetType and
// TargetInfo tell which type of the declaration or expression is annotated,
// TargetPath which part of that type.
type TypeAnnotation struct {
	TargetType           uint8
	TargetInfo           TargetInfo
	TargetPath           TypePath
	TypeIndex            uint16
	NumElementValuePairs uint16
	ElementValuePairs    []ElementValuePair
}

// TargetInfo holds the target of a type annotation. TargetType tells which
// fields are set:
//   - 0x00 and 0x01: TypeParameterIndex;
//   - 0x10: SupertypeIndex;
//   - 0x11 and 0x12: TypeParameterIndex and BoundIndex;
//   - 0x13 to 0x15: none;
//   - 0x16: FormalParameterIndex;
//   - 0x17: ThrowsTypeIndex;
//   - 0x40 and 0x41: TableLength and Table;
//   - 0x42: ExceptionTableIndex;
//   - 0x43 to 0x46: Offset;
//   - 0x47 to 0x4B: Offset and TypeArgumentIndex.
type TargetInfo struct {
	TypeParameterIndex   uint8
	SupertypeIndex       uint16
	BoundIndex           uint8
	FormalParameterIndex uint8
	ThrowsTypeIndex      uint16
	TableLength          uint16
	Table                []LocalVarTargetEntry
	ExceptionTableIndex  uint16
	Offset               uint16
	TypeArgumentIndex    uint8
}

// LocalVarTargetEntry gives the range of code where a local variable holds
// an annotated type.
type LocalVarTargetEntry struct {
	StartPc uint16
	Length  uint16
	Index   uint16
}

// TypePath locates the annotated part of a type.
type TypePath struct {
	PathLength uint8
	Path       []TypePathEntry
}

// TypePathEntry is a step of a TypePath.
type TypePathEntry struct {
	TypePathKind      uint8
	TypeArgumentIndex uint8
}

// EnumConstValue references an enum constant used as an annotation value.
type EnumConstValue struct {
	TypeNameIndex  uint16
	ConstNameIndex uint16
}

// ArrayValue holds the values of an array used as an annotation value.
type ArrayValue struct {
	NumValues uint16
	Values    []ElementValue
}

// StackMapFrame describes a frame of the StackMapTable. OffsetDelta is set
// for every frame type, including the ones where the JVM specification derives
// it from FrameType. Locals holds the locals added by an append frame or all
// the locals of a full frame; a chop frame removes 251 - FrameType locals.
type StackMapFrame struct {
	FrameType   uint8
	OffsetDelta uint16
	Locals      []StackItem
	StackItems  []StackItem
}

// StackItem represents a verification type inside the StackMapTable. Value is
// the constant pool index of the class for an Object item (tag 7), or the
// offset of the new instruction for an Uninitialized item (tag 8).
type StackItem struct {
	Tag   uint8
	Value uint16
}

// BootstrapMethod references a bootstrap method and its arguments.
type BootstrapMethod struct {
	MethodRefIndex uint16
	ArgumentsCount uint16
	Arguments      []uint16
}

// ModuleRequire describes a requires entry of a ModuleInfo.
type ModuleRequire struct {
	NameIndex    uint16
	Flags        uint16
	VersionIndex uint16
}

// ModuleExport describes an exports entry of a ModuleInfo. ToIndex is empty
// for an unqualified export.
type ModuleExport struct {
	PackageIndex uint16
	Flags        uint16
	ToIndex      []uint16
}

// ModuleOpen describes an opens entry of a ModuleInfo. ToIndex is empty for
// an unqualified opening.
type ModuleOpen struct {
	PackageIndex uint16
	Flags        uint16
	ToIndex      []uint16
}

// ModuleProvide describes a provides entry of a ModuleInfo: the service
// interface and its implementations.
type ModuleProvide struct {
	ClassIndex uint16
	WithIndex  []uint16
}

// RecordComponent describes a component of a record class and its
// attributes.
type RecordComponent struct {
	NameIndex       uint16
	DescriptorIndex uint16
	Attributes      []Attribute
}

type attributeDecoder func(reader *binaryReader, cp ConstantPool) Attribute

var attributeDecoders map[Utf8]attributeDecoder

func init() {
	attributeDecoders = map[Utf8]attributeDecoder{
		"Code": func(reader *binaryReader, cp ConstantPool) Attribute {
			return parseCode(reader, cp)
		},
		"ConstantValue":                        fixed[ConstantValue],
		"Deprecated":                           empty(Deprecated{}),
		"Exceptions":                           parseExceptions,
		"InnerClasses":                         parseInnerClasses,
		"LineNumberTable":                      parseLineNumberTable,
		"LocalVariableTable":                   parseLocalVariableTable,
		"LocalVariableTypeTable":               parseLocalVariableTypeTable,
		"MethodParameters":                     parseMethodParameters,
		"RuntimeVisibleAnnotations":            parseVisibleAnnotations,
		"RuntimeInvisibleAnnotations":          parseInvisibleAnnotations,
		"RuntimeVisibleParameterAnnotations":   parseVisibleParamAnnotations,
		"RuntimeInvisibleParameterAnnotations": parseInvisibleParamAnnotations,
		"RuntimeVisibleTypeAnnotations":        parseVisibleTypeAnnotations,
		"RuntimeInvisibleTypeAnnotations":      parseInvisibleTypeAnnotations,
		"AnnotationDefault":                    parseAnnotationDefault,
		"SourceFile":                           fixed[SourceFile],
		"SourceDebugExtension":                 parseSourceDebugExtension,
		"Signature": func(reader *binaryReader, cp ConstantPool) Attribute {
			return Signature(readConstant[Utf8](reader, cp))
		},
		"StackMapTable":       parseStackMapTable,
		"Synthetic":           empty(Synthetic{}),
		"EnclosingMethod":     fixed[EnclosingMethod],
		"BootstrapMethods":    parseBootstrapMethods,
		"Module":              parseModule,
		"ModulePackages":      parseModulePackages,
		"ModuleMainClass":     fixed[ModuleMainClass],
		"NestHost":            fixed[NestHost],
		"NestMembers":         parseNestMembers,
		"PermittedSubclasses": parsePermittedSubclasses,
		"Record":              parseRecord,
	}
}

func empty(attr Attribute) attributeDecoder {
	return func(*binaryReader, ConstantPool) Attribute {
		return attr
	}
}

func parseAttributes(attributes []AttributeInfo, cp ConstantPool) ([]Attribute, error) {
	var attr []Attribute
	for _, a := range attributes {
		reader := &binaryReader{Reader: bytes.NewReader(a.Info)}
		name, err := getConstant[Utf8](cp, a.AttributeNameIndex)
		if err != nil {
			return nil, fmt.Errorf("failed to read attribute name: %w", err)
		}
		decode, ok := attributeDecoders[name]
		if !ok {
			continue
		}
		attr = append(attr, decode(reader, cp))

		if reader.err != nil {
			return nil, fmt.Errorf("failed to read attribute %s: %w", name, reader.err)
		}
	}

	return attr, nil
}

func fixed[T Attribute](reader *binaryReader, _ ConstantPool) Attribute {
	return readEntry[T](reader)
}

func parseExceptions(reader *binaryReader, _ ConstantPool) Attribute {
	table := readIndexes(reader)

	return Exceptions{
		NumberOfExceptions:  uint16(len(table)),
		ExceptionIndexTable: table,
	}
}

func parseInnerClasses(reader *binaryReader, _ ConstantPool) Attribute {
	classes := readTable(reader, readEntry[InnerClassInfo])

	return InnerClasses{
		NumberOfClasses: uint16(len(classes)),
		InnerClassInfo:  classes,
	}
}

func parseLineNumberTable(reader *binaryReader, _ ConstantPool) Attribute {
	table := readTable(reader, readEntry[LineNumberTableEntry])

	return LineNumberTable{
		LineNumberTableLength: uint16(len(table)),
		LineNumberTable:       table,
	}
}

func parseLocalVariableTable(reader *binaryReader, _ ConstantPool) Attribute {
	table := readTable(reader, readEntry[LocalVariableEntry])

	return LocalVariableTable{
		LocalVariableTableLength: uint16(len(table)),
		LocalVariableTable:       table,
	}
}

func parseLocalVariableTypeTable(
	reader *binaryReader,
	_ ConstantPool,
) Attribute {
	table := readTable(reader, readEntry[LocalVariableTypeEntry])

	return LocalVariableTypeTable{
		LocalVariableTypeTableLength: uint16(len(table)),
		LocalVariableTypeTable:       table,
	}
}

func parseMethodParameters(reader *binaryReader, _ ConstantPool) Attribute {
	var count uint8
	reader.read(&count)

	var parameters []MethodParameter
	for i := 0; i < int(count) && reader.err == nil; i++ {
		parameters = append(parameters, readEntry[MethodParameter](reader))
	}

	return MethodParameters{
		MethodParametersCount: uint16(len(parameters)),
		MethodParameters:      parameters,
	}
}

func parseVisibleAnnotations(reader *binaryReader, _ ConstantPool) Attribute {
	annotations := readTable(reader, readAnnotation)

	return RuntimeVisibleAnnotations{
		NumAnnotations: uint16(len(annotations)),
		Annotations:    annotations,
	}
}

func parseInvisibleAnnotations(reader *binaryReader, _ ConstantPool) Attribute {
	annotations := readTable(reader, readAnnotation)

	return RuntimeInvisibleAnnotations{
		NumAnnotations: uint16(len(annotations)),
		Annotations:    annotations,
	}
}

func parseVisibleParamAnnotations(
	reader *binaryReader,
	_ ConstantPool,
) Attribute {
	parameters := readParameterAnnotations(reader)

	return RuntimeVisibleParameterAnnotations{
		NumParameters:        uint16(len(parameters)),
		ParameterAnnotations: parameters,
	}
}

func parseInvisibleParamAnnotations(
	reader *binaryReader,
	_ ConstantPool,
) Attribute {
	parameters := readParameterAnnotations(reader)

	return RuntimeInvisibleParameterAnnotations{
		NumParameters:        uint16(len(parameters)),
		ParameterAnnotations: parameters,
	}
}

func parseVisibleTypeAnnotations(
	reader *binaryReader,
	_ ConstantPool,
) Attribute {
	annotations := readTable(reader, readTypeAnnotation)

	return RuntimeVisibleTypeAnnotations{
		NumAnnotations: uint16(len(annotations)),
		Annotations:    annotations,
	}
}

func parseInvisibleTypeAnnotations(
	reader *binaryReader,
	_ ConstantPool,
) Attribute {
	annotations := readTable(reader, readTypeAnnotation)

	return RuntimeInvisibleTypeAnnotations{
		NumAnnotations: uint16(len(annotations)),
		Annotations:    annotations,
	}
}

func readTypeAnnotation(reader *binaryReader) TypeAnnotation {
	var annotation TypeAnnotation
	reader.read(&annotation.TargetType)
	annotation.TargetInfo = readTargetInfo(reader, annotation.TargetType)
	annotation.TargetPath = readTypePath(reader)

	nested := readAnnotation(reader)
	annotation.TypeIndex = nested.TypeIndex
	annotation.NumElementValuePairs = nested.NumElementValuePairs
	annotation.ElementValuePairs = nested.ElementValuePairs

	return annotation
}

func readTargetInfo(reader *binaryReader, targetType uint8) TargetInfo {
	var info TargetInfo

	switch targetType {
	case 0x00, 0x01:
		reader.read(&info.TypeParameterIndex)
	case 0x10:
		reader.read(&info.SupertypeIndex)
	case 0x11, 0x12:
		reader.read(&info.TypeParameterIndex)
		reader.read(&info.BoundIndex)
	case 0x13, 0x14, 0x15:
	case 0x16:
		reader.read(&info.FormalParameterIndex)
	case 0x17:
		reader.read(&info.ThrowsTypeIndex)
	case 0x40, 0x41:
		info.Table = readTable(reader, readEntry[LocalVarTargetEntry])
		info.TableLength = uint16(len(info.Table))
	case 0x42:
		reader.read(&info.ExceptionTableIndex)
	case 0x43, 0x44, 0x45, 0x46:
		reader.read(&info.Offset)
	case 0x47, 0x48, 0x49, 0x4A, 0x4B:
		reader.read(&info.Offset)
		reader.read(&info.TypeArgumentIndex)
	default:
		reader.fail(fmt.Errorf(
			"%w: unknown type annotation target type: 0x%02X",
			ErrMalformed,
			targetType,
		))
	}

	return info
}

func readTypePath(reader *binaryReader) TypePath {
	var length uint8
	reader.read(&length)

	var path []TypePathEntry
	for i := 0; i < int(length) && reader.err == nil; i++ {
		path = append(path, readEntry[TypePathEntry](reader))
	}

	return TypePath{PathLength: uint8(len(path)), Path: path}
}

func parseAnnotationDefault(reader *binaryReader, _ ConstantPool) Attribute {
	return AnnotationDefault{DefaultValue: readElementValue(reader)}
}

func readParameterAnnotations(reader *binaryReader) []ParameterAnnotation {
	var count uint8
	reader.read(&count)

	var parameters []ParameterAnnotation
	for i := 0; i < int(count) && reader.err == nil; i++ {
		annotations := readTable(reader, readAnnotation)
		parameters = append(parameters, ParameterAnnotation{
			NumAnnotations: uint16(len(annotations)),
			Annotations:    annotations,
		})
	}

	return parameters
}

func readAnnotation(reader *binaryReader) Annotation {
	var annotation Annotation
	reader.read(&annotation.TypeIndex)
	annotation.ElementValuePairs = readTable(reader, readElementValuePair)
	annotation.NumElementValuePairs = uint16(len(annotation.ElementValuePairs))

	return annotation
}

func readElementValuePair(reader *binaryReader) ElementValuePair {
	var pair ElementValuePair
	reader.read(&pair.ElementNameIndex)
	pair.Value = readElementValue(reader)

	return pair
}

func readElementValue(reader *binaryReader) ElementValue {
	var value ElementValue
	reader.read(&value.Tag)

	switch value.Tag {
	case 'B', 'C', 'D', 'F', 'I', 'J', 'S', 'Z', 's', 'c':
		reader.read(&value.Value)
	case 'e':
		reader.read(&value.EnumValue)
	case '@':
		annotation := readAnnotation(reader)
		value.AnnotationValue = &annotation
	case '[':
		values := readTable(reader, readElementValue)
		value.ArrayValue = ArrayValue{
			NumValues: uint16(len(values)),
			Values:    values,
		}
	default:
		reader.fail(fmt.Errorf(
			"%w: unknown element value tag: %q",
			ErrMalformed,
			value.Tag,
		))
	}

	return value
}

func parseSourceDebugExtension(reader *binaryReader, _ ConstantPool) Attribute {
	extension := SourceDebugExtension{
		DebugExtension: make([]byte, reader.Len()),
	}
	reader.read(extension.DebugExtension)

	return extension
}

func parseStackMapTable(reader *binaryReader, _ ConstantPool) Attribute {
	frames := readTable(reader, readStackMapFrame)

	return StackMapTable{
		NumberOfEntries: uint16(len(frames)),
		Entries:         frames,
	}
}

func readStackMapFrame(reader *binaryReader) StackMapFrame {
	var frame StackMapFrame
	reader.read(&frame.FrameType)

	switch {
	case frame.FrameType < 64:
		frame.OffsetDelta = uint16(frame.FrameType)
	case frame.FrameType < 128:
		frame.OffsetDelta = uint16(frame.FrameType - 64)
		frame.StackItems = []StackItem{readStackItem(reader)}
	case frame.FrameType < 247:
		reader.fail(fmt.Errorf(
			"%w: reserved stack map frame type: %d",
			ErrMalformed,
			frame.FrameType,
		))
	case frame.FrameType == 247:
		reader.read(&frame.OffsetDelta)
		frame.StackItems = []StackItem{readStackItem(reader)}
	case frame.FrameType < 252:
		reader.read(&frame.OffsetDelta)
	case frame.FrameType < 255:
		reader.read(&frame.OffsetDelta)
		for i := 251; i < int(frame.FrameType); i++ {
			frame.Locals = append(frame.Locals, readStackItem(reader))
		}
	default:
		reader.read(&frame.OffsetDelta)
		frame.Locals = readTable(reader, readStackItem)
		frame.StackItems = readTable(reader, readStackItem)
	}

	return frame
}

func readStackItem(reader *binaryReader) StackItem {
	var item StackItem
	reader.read(&item.Tag)

	switch {
	case item.Tag == 7 || item.Tag == 8:
		reader.read(&item.Value)
	case item.Tag > 8:
		reader.fail(fmt.Errorf(
			"%w: unknown verification type tag: %d",
			ErrMalformed,
			item.Tag,
		))
	}

	return item
}

func parseBootstrapMethods(reader *binaryReader, _ ConstantPool) Attribute {
	methods := readTable(reader, readBootstrapMethod)

	return BootstrapMethods{
		NumBootstrapMethods: uint16(len(methods)),
		BootstrapMethods:    methods,
	}
}

func readBootstrapMethod(reader *binaryReader) BootstrapMethod {
	var method BootstrapMethod
	reader.read(&method.MethodRefIndex)
	method.Arguments = readIndexes(reader)
	method.ArgumentsCount = uint16(len(method.Arguments))

	return method
}

func parseModule(reader *binaryReader, _ ConstantPool) Attribute {
	var module ModuleInfo
	reader.read(&module.NameIndex)
	reader.read(&module.Flags)
	reader.read(&module.VersionIndex)
	module.Requires = readTable(reader, readEntry[ModuleRequire])
	module.Exports = readTable(reader, readModuleExport)
	module.Opens = readTable(reader, readModuleOpen)
	module.Uses = readIndexes(reader)
	module.Provides = readTable(reader, readModuleProvide)

	return module
}

func readModuleExport(reader *binaryReader) ModuleExport {
	var export ModuleExport
	reader.read(&export.PackageIndex)
	reader.read(&export.Flags)
	export.ToIndex = readIndexes(reader)

	return export
}

func readModuleOpen(reader *binaryReader) ModuleOpen {
	var open ModuleOpen
	reader.read(&open.PackageIndex)
	reader.read(&open.Flags)
	open.ToIndex = readIndexes(reader)

	return open
}

func readModuleProvide(reader *binaryReader) ModuleProvide {
	var provide ModuleProvide
	reader.read(&provide.ClassIndex)
	provide.WithIndex = readIndexes(reader)

	return provide
}

func parseModulePackages(reader *binaryReader, _ ConstantPool) Attribute {
	packages := readIndexes(reader)

	return ModulePackages{
		NumberOfPackages: uint16(len(packages)),
		PackageIndex:     packages,
	}
}

func parseNestMembers(reader *binaryReader, _ ConstantPool) Attribute {
	members := readIndexes(reader)

	return NestMembers{
		NumberOfMembers: uint16(len(members)),
		ClassIndex:      members,
	}
}

func parsePermittedSubclasses(reader *binaryReader, _ ConstantPool) Attribute {
	subclasses := readIndexes(reader)

	return PermittedSubclasses{
		NumberOfSubclasses: uint16(len(subclasses)),
		SubclassIndex:      subclasses,
	}
}

func parseRecord(reader *binaryReader, cp ConstantPool) Attribute {
	components := readTable(reader, func(reader *binaryReader) RecordComponent {
		var component RecordComponent
		reader.read(&component.NameIndex)
		reader.read(&component.DescriptorIndex)
		component.Attributes = readNestedAttributes(reader, cp)

		return component
	})

	return Record{
		ComponentsCount: uint16(len(components)),
		Components:      components,
	}
}

func parseCode(reader *binaryReader, cp ConstantPool) Code {
	var code Code
	reader.read(&code.MaxStack)
	reader.read(&code.MaxLocals)
	code.Code = readInstructions(reader, cp)
	code.ExceptionTable = readExceptionTable(reader)
	code.Attributes = readNestedAttributes(reader, cp)
	return code
}

func readInstructions(reader *binaryReader, cp ConstantPool) []interface{} {
	var instructions []interface{}
	var codeLength uint32
	reader.read(&codeLength)
	start := reader.Len()
	for start-reader.Len() < int(codeLength) {
		pc := start - reader.Len()
		instructions = append(instructions, decodeInstruction(reader, cp, start))

		if start-reader.Len() > int(codeLength) {
			reader.fail(fmt.Errorf("%w: exceeds code length: %d", ErrMalformed, codeLength))
		}
		if reader.err != nil {
			reader.err = fmt.Errorf("failed to read instruction at offset %d: %w", pc, reader.err)
			break
		}
	}
	return instructions
}

func readExceptionTable(reader *binaryReader) []ExceptionTableEntry {
	var exceptionTableLength uint16
	reader.read(&exceptionTableLength)
	exceptionTable := make([]ExceptionTableEntry, exceptionTableLength)
	for i := 0; i < int(exceptionTableLength); i++ {
		exception := &ExceptionTableEntry{}
		reader.read(&exception.StartPc)
		reader.read(&exception.EndPc)
		reader.read(&exception.HandlerPc)
		reader.read(&exception.CatchType)
		exceptionTable[i] = *exception
	}
	return exceptionTable
}

func readNestedAttributes(reader *binaryReader, cp ConstantPool) []Attribute {
	var attributesCount uint16
	reader.read(&attributesCount)
	nestedAttributes := make([]AttributeInfo, attributesCount)
	for i := 0; i < int(attributesCount); i++ {
		attribute := &AttributeInfo{}
		reader.read(&attribute.AttributeNameIndex)
		reader.read(&attribute.AttributeLength)
		if int64(attribute.AttributeLength) > int64(reader.Len()) {
			reader.fail(fmt.Errorf("%w: invalid attribute length: %d", ErrMalformed, attribute.AttributeLength))
			break
		}
		attribute.Info = make([]byte, attribute.AttributeLength)
		reader.read(attribute.Info)
		nestedAttributes[i] = *attribute
	}
	if reader.err != nil {
		return nil
	}
	nested, err := parseAttributes(nestedAttributes, cp)
	if err != nil {
		reader.fail(err)
	}
	return nested
}

type binaryReader struct {
	*bytes.Reader
	err error
}

func (r *binaryReader) read(data interface{}) {
	if r.err != nil {
		return
	}
	if err := binary.Read(r.Reader, binary.BigEndian, data); err != nil {
		r.err = fmt.Errorf("%w: exceeds attribute length: %d", ErrMalformed, r.Size())
	}
}

func (r *binaryReader) fail(err error) {
	if r.err == nil {
		r.err = err
	}
}

func skipSwitchPadding(reader *binaryReader, codeStart int) {
	pc := codeStart - reader.Len() // address right after the opcode
	if padding := (4 - pc%4) % 4; padding > 0 {
		_, _ = reader.Seek(int64(padding), io.SeekCurrent)
	}
}

func readMethodTarget(reader *binaryReader, cp ConstantPool) (Methodref, bool) {
	var index uint16
	reader.read(&index)
	if ref, ok := cp[index].(InterfaceMethodref); ok {
		return Methodref(ref), true
	}
	ref, err := getConstant[Methodref](cp, index)
	if err != nil {
		reader.fail(err)
	}
	return ref, false
}

func readConstant[T any](reader *binaryReader, cp ConstantPool) T {
	var index uint16
	reader.read(&index)
	value, err := getConstant[T](cp, index)
	if err != nil {
		reader.fail(err)
	}
	return value
}

func readEntry[T any](reader *binaryReader) T {
	var entry T
	reader.read(&entry)

	return entry
}

func readIndexes(reader *binaryReader) []uint16 {
	return readTable(reader, readEntry[uint16])
}

func readTable[T any](reader *binaryReader, read func(*binaryReader) T) []T {
	var count uint16
	reader.read(&count)

	var table []T
	for i := 0; i < int(count) && reader.err == nil; i++ {
		table = append(table, read(reader))
	}

	return table
}
