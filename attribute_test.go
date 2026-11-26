package classfileparser

import (
	"errors"
	"reflect"
	"testing"
)

func attributeConstantPool() ConstantPool {
	return ConstantPool{
		1: Utf8("Code"),
		2: Utf8("Signature"),
		3: Utf8("TT;"),
		4: Class("Foo"),
		5: Utf8("Unknown"),
		6: Utf8("RuntimeVisibleAnnotations"),
		7: Utf8("StackMapTable"),
		8: Utf8("RuntimeVisibleTypeAnnotations"),
	}
}

func TestParseAttributesCode(t *testing.T) {
	nested := testAttribute{name: 2, info: u2(3)}
	exceptions := []ExceptionTableEntry{{StartPc: 0, EndPc: 1, HandlerPc: 1, CatchType: 4}}

	attrs, err := parseAttributes([]AttributeInfo{{AttributeNameIndex: 1, Info: codeInfo([]byte{0x00, 0xB1}, exceptions, nested)}}, attributeConstantPool())
	if err != nil {
		t.Fatalf("parseAttributes failed: %v", err)
	}

	want := []Attribute{Code{
		MaxStack:       1,
		MaxLocals:      1,
		Code:           []interface{}{Nop{}, Return{}},
		ExceptionTable: exceptions,
		Attributes:     []Attribute{Signature("TT;")},
	}}
	if !reflect.DeepEqual(attrs, want) {
		t.Fatalf("got %#v, want %#v", attrs, want)
	}
}

func TestParseAttributesRecognized(t *testing.T) {
	cases := map[string]Attribute{
		"Deprecated": Deprecated{},
		"Signature":  Signature("TT;"),
		"Synthetic":  Synthetic{},
	}

	for name, want := range cases {
		t.Run(name, func(t *testing.T) {
			cp := attributeConstantPool()
			cp[10] = Utf8(name)
			attrs, err := parseAttributes([]AttributeInfo{{AttributeNameIndex: 10, Info: u2(3)}}, cp)
			if err != nil {
				t.Fatalf("parseAttributes failed: %v", err)
			}
			if !reflect.DeepEqual(attrs, []Attribute{want}) {
				t.Fatalf("got %#v, want %#v", attrs, want)
			}
		})
	}
}

func annotationInfo() []byte {
	return cat(
		u2(3), u2(6),
		u2(2), u1('I'), u2(7),
		u2(2), u1('c'), u2(3),
		u2(2), u1('e'), u2(3), u2(2),
		u2(2), u1('@'), u2(3), u2(0),
		u2(2), u1('['), u2(2), u1('s'), u2(2), u1('Z'), u2(7),
		u2(2), u1('['), u2(0),
	)
}

func decodedAnnotation() Annotation {
	pair := func(value ElementValue) ElementValuePair {
		return ElementValuePair{ElementNameIndex: 2, Value: value}
	}

	return Annotation{
		TypeIndex:            3,
		NumElementValuePairs: 6,
		ElementValuePairs: []ElementValuePair{
			pair(ElementValue{Tag: 'I', Value: 7}),
			pair(ElementValue{Tag: 'c', Value: 3}),
			pair(ElementValue{
				Tag:       'e',
				EnumValue: EnumConstValue{TypeNameIndex: 3, ConstNameIndex: 2},
			}),
			pair(ElementValue{
				Tag:             '@',
				AnnotationValue: &Annotation{TypeIndex: 3},
			}),
			pair(ElementValue{
				Tag: '[',
				ArrayValue: ArrayValue{
					NumValues: 2,
					Values: []ElementValue{
						{Tag: 's', Value: 2},
						{Tag: 'Z', Value: 7},
					},
				},
			}),
			pair(ElementValue{Tag: '['}),
		},
	}
}

func typeAnnotationsInfo() []byte {
	target := func(targetType uint8, info ...[]byte) []byte {
		return cat(u1(targetType), cat(info...), u1(0), u2(3), u2(0))
	}

	return cat(
		u2(12),
		target(0x00, u1(1)),
		target(0x10, u2(0xFFFF)),
		target(0x11, u1(1), u1(2)),
		target(0x13),
		target(0x16, u1(3)),
		target(0x17, u2(4)),
		target(0x40, u2(1), u2(0), u2(5), u2(2)),
		target(0x42, u2(1)),
		target(0x43, u2(8)),
		target(0x47, u2(9), u1(1)),
		cat(u1(0x13), u1(2), u1(3), u1(0), u1(0), u1(1), u2(3), u2(0)),
		cat(u1(0x13), u1(0), u2(3), u2(1), u2(2), u1('I'), u2(7)),
	)
}

func decodedTypeAnnotations() []TypeAnnotation {
	target := func(targetType uint8, info TargetInfo) TypeAnnotation {
		return TypeAnnotation{
			TargetType: targetType,
			TargetInfo: info,
			TypeIndex:  3,
		}
	}

	return []TypeAnnotation{
		target(0x00, TargetInfo{TypeParameterIndex: 1}),
		target(0x10, TargetInfo{SupertypeIndex: 0xFFFF}),
		target(0x11, TargetInfo{TypeParameterIndex: 1, BoundIndex: 2}),
		target(0x13, TargetInfo{}),
		target(0x16, TargetInfo{FormalParameterIndex: 3}),
		target(0x17, TargetInfo{ThrowsTypeIndex: 4}),
		target(0x40, TargetInfo{
			TableLength: 1,
			Table: []LocalVarTargetEntry{
				{StartPc: 0, Length: 5, Index: 2},
			},
		}),
		target(0x42, TargetInfo{ExceptionTableIndex: 1}),
		target(0x43, TargetInfo{Offset: 8}),
		target(0x47, TargetInfo{Offset: 9, TypeArgumentIndex: 1}),
		{
			TargetType: 0x13,
			TargetPath: TypePath{
				PathLength: 2,
				Path: []TypePathEntry{
					{TypePathKind: 3, TypeArgumentIndex: 0},
					{TypePathKind: 0, TypeArgumentIndex: 1},
				},
			},
			TypeIndex: 3,
		},
		{
			TargetType:           0x13,
			TypeIndex:            3,
			NumElementValuePairs: 1,
			ElementValuePairs: []ElementValuePair{
				{ElementNameIndex: 2, Value: ElementValue{Tag: 'I', Value: 7}},
			},
		},
	}
}

func TestParseAttributesDecoded(t *testing.T) {
	cases := map[string]struct {
		info []byte
		want Attribute
	}{
		"ConstantValue": {
			u2(7),
			ConstantValue{ConstantValueIndex: 7},
		},
		"Exceptions": {
			cat(u2(2), u2(4), u2(9)),
			Exceptions{
				NumberOfExceptions:  2,
				ExceptionIndexTable: []uint16{4, 9},
			},
		},
		"InnerClasses": {
			cat(u2(1), u2(4), u2(6), u2(5), u2(0x0009)),
			InnerClasses{
				NumberOfClasses: 1,
				InnerClassInfo: []InnerClassInfo{{
					InnerClassIndex:       4,
					OuterClassIndex:       6,
					InnerNameIndex:        5,
					InnerClassAccessFlags: 0x0009,
				}},
			},
		},
		"LineNumberTable": {
			cat(u2(2), u2(0), u2(10), u2(4), u2(11)),
			LineNumberTable{
				LineNumberTableLength: 2,
				LineNumberTable: []LineNumberTableEntry{
					{StartPc: 0, LineNumber: 10},
					{StartPc: 4, LineNumber: 11},
				},
			},
		},
		"LocalVariableTable": {
			cat(u2(1), u2(0), u2(5), u2(2), u2(3), u2(1)),
			LocalVariableTable{
				LocalVariableTableLength: 1,
				LocalVariableTable: []LocalVariableEntry{{
					StartPc:        0,
					Length:         5,
					NameIndex:      2,
					SignatureIndex: 3,
					Index:          1,
				}},
			},
		},
		"LocalVariableTypeTable": {
			cat(u2(1), u2(1), u2(4), u2(2), u2(3), u2(0)),
			LocalVariableTypeTable{
				LocalVariableTypeTableLength: 1,
				LocalVariableTypeTable: []LocalVariableTypeEntry{{
					StartPc:        1,
					Length:         4,
					NameIndex:      2,
					SignatureIndex: 3,
					Index:          0,
				}},
			},
		},
		"MethodParameters": {
			cat(u1(2), u2(2), u2(0), u2(0), u2(0x1000)),
			MethodParameters{
				MethodParametersCount: 2,
				MethodParameters: []MethodParameter{
					{NameIndex: 2},
					{AccessFlags: 0x1000},
				},
			},
		},
		"RuntimeVisibleAnnotations": {
			cat(u2(1), annotationInfo()),
			RuntimeVisibleAnnotations{
				NumAnnotations: 1,
				Annotations:    []Annotation{decodedAnnotation()},
			},
		},
		"RuntimeInvisibleAnnotations": {
			cat(u2(1), annotationInfo()),
			RuntimeInvisibleAnnotations{
				NumAnnotations: 1,
				Annotations:    []Annotation{decodedAnnotation()},
			},
		},
		"RuntimeVisibleParameterAnnotations": {
			cat(u1(2), u2(1), annotationInfo(), u2(0)),
			RuntimeVisibleParameterAnnotations{
				NumParameters: 2,
				ParameterAnnotations: []ParameterAnnotation{
					{
						NumAnnotations: 1,
						Annotations:    []Annotation{decodedAnnotation()},
					},
					{},
				},
			},
		},
		"RuntimeInvisibleParameterAnnotations": {
			cat(u1(1), u2(1), annotationInfo()),
			RuntimeInvisibleParameterAnnotations{
				NumParameters: 1,
				ParameterAnnotations: []ParameterAnnotation{{
					NumAnnotations: 1,
					Annotations:    []Annotation{decodedAnnotation()},
				}},
			},
		},
		"RuntimeVisibleTypeAnnotations": {
			typeAnnotationsInfo(),
			RuntimeVisibleTypeAnnotations{
				NumAnnotations: 12,
				Annotations:    decodedTypeAnnotations(),
			},
		},
		"RuntimeInvisibleTypeAnnotations": {
			typeAnnotationsInfo(),
			RuntimeInvisibleTypeAnnotations{
				NumAnnotations: 12,
				Annotations:    decodedTypeAnnotations(),
			},
		},
		"AnnotationDefault": {
			cat(u1('['), u2(1), u1('I'), u2(7)),
			AnnotationDefault{DefaultValue: ElementValue{
				Tag: '[',
				ArrayValue: ArrayValue{
					NumValues: 1,
					Values:    []ElementValue{{Tag: 'I', Value: 7}},
				},
			}},
		},
		"SourceFile": {
			u2(3),
			SourceFile{SourcefileIndex: 3},
		},
		"SourceDebugExtension": {
			[]byte("SMAP"),
			SourceDebugExtension{DebugExtension: []byte("SMAP")},
		},
		"StackMapTable": {
			cat(
				u2(8),
				u1(3),
				u1(64+5), u1(7), u2(4),
				u1(247), u2(300), u1(8), u2(12),
				u1(249), u2(2),
				u1(251), u2(400),
				u1(253), u2(1), u1(1), u1(4),
				u1(255), u2(9), u2(2), u1(0), u1(6), u2(1), u1(5),
				u1(255), u2(0), u2(0), u2(0),
			),
			StackMapTable{
				NumberOfEntries: 8,
				Entries: []StackMapFrame{
					{FrameType: 3, OffsetDelta: 3},
					{
						FrameType:   69,
						OffsetDelta: 5,
						StackItems:  []StackItem{{Tag: 7, Value: 4}},
					},
					{
						FrameType:   247,
						OffsetDelta: 300,
						StackItems:  []StackItem{{Tag: 8, Value: 12}},
					},
					{FrameType: 249, OffsetDelta: 2},
					{FrameType: 251, OffsetDelta: 400},
					{
						FrameType:   253,
						OffsetDelta: 1,
						Locals:      []StackItem{{Tag: 1}, {Tag: 4}},
					},
					{
						FrameType:   255,
						OffsetDelta: 9,
						Locals:      []StackItem{{Tag: 0}, {Tag: 6}},
						StackItems:  []StackItem{{Tag: 5}},
					},
					{FrameType: 255},
				},
			},
		},
		"EnclosingMethod": {
			cat(u2(4), u2(0)),
			EnclosingMethod{ClassIndex: 4},
		},
		"BootstrapMethods": {
			cat(u2(2), u2(7), u2(2), u2(8), u2(9), u2(10), u2(0)),
			BootstrapMethods{
				NumBootstrapMethods: 2,
				BootstrapMethods: []BootstrapMethod{
					{
						MethodRefIndex: 7,
						ArgumentsCount: 2,
						Arguments:      []uint16{8, 9},
					},
					{MethodRefIndex: 10},
				},
			},
		},
		"Module": {
			cat(
				u2(2), u2(0x0020), u2(3),
				u2(1), u2(4), u2(0x8000), u2(0),
				u2(2), u2(5), u2(0), u2(0), u2(6), u2(0x1000), u2(1), u2(7),
				u2(1), u2(5), u2(0), u2(2), u2(7), u2(8),
				u2(1), u2(9),
				u2(1), u2(9), u2(2), u2(10), u2(11),
			),
			ModuleInfo{
				NameIndex:    2,
				Flags:        0x0020,
				VersionIndex: 3,
				Requires: []ModuleRequire{
					{NameIndex: 4, Flags: 0x8000},
				},
				Exports: []ModuleExport{
					{PackageIndex: 5},
					{PackageIndex: 6, Flags: 0x1000, ToIndex: []uint16{7}},
				},
				Opens: []ModuleOpen{
					{PackageIndex: 5, ToIndex: []uint16{7, 8}},
				},
				Uses: []uint16{9},
				Provides: []ModuleProvide{
					{ClassIndex: 9, WithIndex: []uint16{10, 11}},
				},
			},
		},
		"Record": {
			cat(
				u2(2),
				u2(2), u2(3), attributes([]testAttribute{{name: 2, info: u2(3)}}),
				u2(5), u2(3), u2(0),
			),
			Record{
				ComponentsCount: 2,
				Components: []RecordComponent{
					{
						NameIndex:       2,
						DescriptorIndex: 3,
						Attributes:      []Attribute{Signature("TT;")},
					},
					{NameIndex: 5, DescriptorIndex: 3},
				},
			},
		},
		"ModulePackages": {
			cat(u2(1), u2(6)),
			ModulePackages{NumberOfPackages: 1, PackageIndex: []uint16{6}},
		},
		"ModuleMainClass": {
			u2(4),
			ModuleMainClass{MainClassIndex: 4},
		},
		"NestHost": {
			u2(4),
			NestHost{HostClassIndex: 4},
		},
		"NestMembers": {
			cat(u2(2), u2(4), u2(6)),
			NestMembers{NumberOfMembers: 2, ClassIndex: []uint16{4, 6}},
		},
		"PermittedSubclasses": {
			cat(u2(1), u2(4)),
			PermittedSubclasses{
				NumberOfSubclasses: 1,
				SubclassIndex:      []uint16{4},
			},
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			cp := attributeConstantPool()
			cp[10] = Utf8(name)
			info := []AttributeInfo{{AttributeNameIndex: 10, Info: c.info}}

			attrs, err := parseAttributes(info, cp)

			if err != nil {
				t.Fatalf("parseAttributes failed: %v", err)
			}
			if !reflect.DeepEqual(attrs, []Attribute{c.want}) {
				t.Fatalf("got %#v, want %#v", attrs, c.want)
			}
		})
	}
}

func TestParseAttributesTruncated(t *testing.T) {
	cases := map[string][]byte{
		"ConstantValue":          u1(0),
		"Exceptions":             cat(u2(2), u2(4)),
		"InnerClasses":           cat(u2(1), u2(4), u2(6)),
		"LineNumberTable":        cat(u2(1), u2(0)),
		"LocalVariableTable":     cat(u2(1), u2(0), u2(5)),
		"LocalVariableTypeTable": cat(u2(1), u2(0), u2(5)),
		"MethodParameters":       cat(u1(2), u2(2), u2(0)),
		"RuntimeVisibleAnnotations": cat(
			u2(1), u2(3), u2(1), u2(2), u1('['), u2(2), u1('I'),
		),
		"RuntimeInvisibleAnnotations": cat(u2(1), u2(3), u2(1), u2(2)),
		"RuntimeVisibleParameterAnnotations": cat(
			u1(2), u2(1), u2(3), u2(1), u2(2), u1('@'), u2(3),
		),
		"RuntimeInvisibleParameterAnnotations": cat(u1(2), u2(0)),
		"RuntimeVisibleTypeAnnotations": cat(
			u2(1), u1(0x13), u1(1), u1(3),
		),
		"RuntimeInvisibleTypeAnnotations": cat(
			u2(1), u1(0x40), u2(1), u2(0),
		),
		"AnnotationDefault": u1('s'),
		"SourceFile":        nil,
		"StackMapTable": cat(
			u2(1), u1(255), u2(0), u2(1), u1(7),
		),
		"EnclosingMethod": u2(4),
		"Module": cat(
			u2(2), u2(0), u2(0), u2(0), u2(0), u2(0), u2(0), u2(1), u2(9),
		),
		"BootstrapMethods":    cat(u2(1), u2(7), u2(1)),
		"ModulePackages":      u2(1),
		"Record":              cat(u2(1), u2(2), u2(3), u2(1), u2(2)),
		"ModuleMainClass":     u1(0),
		"NestHost":            nil,
		"NestMembers":         cat(u2(2), u2(4)),
		"PermittedSubclasses": u2(1),
	}

	for name, info := range cases {
		t.Run(name, func(t *testing.T) {
			cp := attributeConstantPool()
			cp[10] = Utf8(name)
			attr := AttributeInfo{AttributeNameIndex: 10, Info: info}

			_, err := parseAttributes([]AttributeInfo{attr}, cp)

			if !errors.Is(err, ErrMalformed) || isTruncation(err) {
				t.Fatalf("got %v, want a malformed class file error", err)
			}
		})
	}
}

func TestParseAttributesUnknownName(t *testing.T) {
	attrs, err := parseAttributes([]AttributeInfo{{AttributeNameIndex: 5, Info: []byte("anything")}}, attributeConstantPool())
	if err != nil || len(attrs) != 0 {
		t.Fatalf("got %#v, %v, want no attribute", attrs, err)
	}
}

func TestParseAttributesMalformed(t *testing.T) {
	cases := map[string]struct {
		attribute AttributeInfo
		message   string
	}{
		"missing name": {
			AttributeInfo{AttributeNameIndex: 9},
			"failed to read attribute name: malformed class file: invalid constant pool index: 9",
		},
		"name of wrong type": {
			AttributeInfo{AttributeNameIndex: 4},
			"failed to read attribute name: malformed class file: invalid constant pool type at index 4: classfileparser.Class",
		},
		"empty Code": {
			AttributeInfo{AttributeNameIndex: 1},
			"failed to read attribute Code: malformed class file: exceeds attribute length: 0",
		},
		"bytecode shorter than code length": {
			AttributeInfo{AttributeNameIndex: 1, Info: cat(u2(1), u2(1), u4(5))},
			"failed to read attribute Code: failed to read instruction at offset 0: malformed class file: exceeds attribute length: 8",
		},
		"truncated exception table": {
			AttributeInfo{AttributeNameIndex: 1, Info: cat(u2(1), u2(1), u4(1), u1(0xB1), u2(1), u2(0))},
			"failed to read attribute Code: malformed class file: exceeds attribute length: 13",
		},
		"nested attribute longer than Code": {
			AttributeInfo{AttributeNameIndex: 1, Info: cat(u2(1), u2(1), u4(1), u1(0xB1), u2(0), u2(1), u2(2), u4(100))},
			"failed to read attribute Code: malformed class file: invalid attribute length: 100",
		},
		"invalid nested attribute": {
			AttributeInfo{AttributeNameIndex: 1, Info: codeInfo([]byte{0xB1}, nil, testAttribute{name: 9})},
			"failed to read attribute Code: failed to read attribute name: malformed class file: invalid constant pool index: 9",
		},
		"empty Signature": {
			AttributeInfo{AttributeNameIndex: 2},
			"failed to read attribute Signature: malformed class file: exceeds attribute length: 0",
		},
		"unknown element value tag": {
			AttributeInfo{
				AttributeNameIndex: 6,
				Info:               cat(u2(1), u2(3), u2(1), u2(2), u1('X')),
			},
			"failed to read attribute RuntimeVisibleAnnotations: " +
				"malformed class file: unknown element value tag: 'X'",
		},
		"unknown type annotation target type": {
			AttributeInfo{AttributeNameIndex: 8, Info: cat(u2(1), u1(0x02))},
			"failed to read attribute RuntimeVisibleTypeAnnotations: " +
				"malformed class file: " +
				"unknown type annotation target type: 0x02",
		},
		"reserved stack map frame type": {
			AttributeInfo{AttributeNameIndex: 7, Info: cat(u2(1), u1(128))},
			"failed to read attribute StackMapTable: " +
				"malformed class file: reserved stack map frame type: 128",
		},
		"unknown verification type tag": {
			AttributeInfo{AttributeNameIndex: 7, Info: cat(u2(1), u1(64), u1(9))},
			"failed to read attribute StackMapTable: " +
				"malformed class file: unknown verification type tag: 9",
		},
		"Signature of wrong type": {
			AttributeInfo{AttributeNameIndex: 2, Info: u2(4)},
			"failed to read attribute Signature: malformed class file: invalid constant pool type at index 4: classfileparser.Class",
		},
	}

	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			_, err := parseAttributes([]AttributeInfo{c.attribute}, attributeConstantPool())
			if !errors.Is(err, ErrMalformed) || isTruncation(err) || err.Error() != c.message {
				t.Fatalf("got %v, want %s", err, c.message)
			}
		})
	}
}
