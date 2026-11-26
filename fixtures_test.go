package classfileparser

import (
	"bytes"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

const fixturesRoot = "testdata/java/class"

func openFixture(t *testing.T, name string) (*ClassFile, *ClassStruct) {
	t.Helper()

	path := filepath.Join(fixturesRoot, name+".class")
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("failed to open %s – compile the fixtures with testdata/java/build.sh: %v", path, err)
	}

	cf, err := Open(bytes.NewReader(data))
	if err != nil {
		t.Fatalf("Open %s failed: %v", name, err)
	}
	cs, err := cf.GetClassFile()
	if err != nil {
		t.Fatalf("GetClassFile %s failed: %v", name, err)
	}
	return cf, cs
}

func fixture(t *testing.T, name string) *ClassStruct {
	t.Helper()
	_, cs := openFixture(t, name)
	return cs
}

func findMethod(t *testing.T, cs *ClassStruct, name string) Method {
	t.Helper()
	for _, m := range cs.Methods {
		if m.Name == name {
			return m
		}
	}
	t.Fatalf("method %s not found in %s", name, cs.ThisClass)
	return Method{}
}

func findField(t *testing.T, cs *ClassStruct, name string) Field {
	t.Helper()
	for _, f := range cs.Fields {
		if f.Name == name {
			return f
		}
	}
	t.Fatalf("field %s not found in %s", name, cs.ThisClass)
	return Field{}
}

func codeOf(t *testing.T, m Method) Code {
	t.Helper()
	for _, attr := range m.Attributes {
		if code, ok := attr.(Code); ok {
			return code
		}
	}
	t.Fatalf("method %s has no Code attribute", m.Name)
	return Code{}
}

func hasAttribute[T any](attrs []Attribute) bool {
	for _, attr := range attrs {
		if _, ok := attr.(T); ok {
			return true
		}
	}
	return false
}

func attributeOf[T any](t *testing.T, attrs []Attribute) T {
	t.Helper()
	for _, attr := range attrs {
		if value, ok := attr.(T); ok {
			return value
		}
	}

	var zero T
	t.Fatalf("missing %T attribute", zero)
	return zero
}

func constantPoolOf(t *testing.T, cf *ClassFile) ConstantPool {
	t.Helper()
	cp, err := cf.GetConstantPool()
	if err != nil {
		t.Fatalf("GetConstantPool failed: %v", err)
	}

	return cp
}

func constants(cp ConstantPool, indexes []uint16) []interface{} {
	var values []interface{}
	for _, index := range indexes {
		values = append(values, cp[index])
	}

	return values
}

func signatureOf(attrs []Attribute) Signature {
	for _, attr := range attrs {
		if s, ok := attr.(Signature); ok {
			return s
		}
	}
	return ""
}

func checkInstructions(t *testing.T, cs *ClassStruct, want map[string][]interface{}) {
	t.Helper()
	for name, instructions := range want {
		t.Run(name, func(t *testing.T) {
			if got := codeOf(t, findMethod(t, cs, name)).Code; !reflect.DeepEqual(got, instructions) {
				t.Fatalf("got %#v\nwant %#v", got, instructions)
			}
		})
	}
}

func TestFixturesParse(t *testing.T) {
	count := 0
	err := filepath.WalkDir(fixturesRoot, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(path, ".class") {
			return err
		}
		count++
		openFixture(t, strings.TrimSuffix(strings.TrimPrefix(path, fixturesRoot+string(filepath.Separator)), ".class"))
		return nil
	})
	if err != nil {
		t.Fatalf("failed to walk %s – compile the fixtures with testdata/java/build.sh: %v", fixturesRoot, err)
	}
	if count < 32 {
		t.Fatalf("found %d compiled fixtures, want at least 32", count)
	}
}

func TestFixtureMembers(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Members")
	cp := constantPoolOf(t, cf)

	if cs.Version.MajorVersion != 61 || cs.ThisClass != "testcases/Members" || cs.SuperClass != "java/lang/Object" || len(cs.Interfaces) != 0 {
		t.Fatalf("unexpected header: %+v", cs)
	}
	if want := []string{"ACC_PUBLIC", "ACC_SUPER"}; !reflect.DeepEqual(cs.Access, want) {
		t.Fatalf("got class flags %v, want %v", cs.Access, want)
	}
	source := attributeOf[SourceFile](t, cs.Attributes)
	if got := cp[source.SourcefileIndex]; got != Utf8("Members.java") {
		t.Fatalf("got source file %#v, want Members.java", got)
	}
}

func TestFixtureMembersFields(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Members")
	cp := constantPoolOf(t, cf)

	fields := map[string]struct {
		access []string
		typ    string
	}{
		"ANSWER":  {[]string{"ACC_PUBLIC", "ACC_STATIC", "ACC_FINAL"}, "I"},
		"name":    {[]string{"ACC_PRIVATE"}, "Ljava/lang/String;"},
		"counter": {[]string{"ACC_PROTECTED", "ACC_VOLATILE"}, "J"},
		"flag":    {[]string{"ACC_TRANSIENT"}, "Z"},
	}
	for name, want := range fields {
		f := findField(t, cs, name)
		if !reflect.DeepEqual(f.Access, want.access) || f.Type != want.typ {
			t.Errorf("field %s: got %v %s, want %v %s", name, f.Access, f.Type, want.access, want.typ)
		}
	}
	answer := findField(t, cs, "ANSWER").Attributes
	value := attributeOf[ConstantValue](t, answer)
	if got := cp[value.ConstantValueIndex]; got != int32(42) {
		t.Errorf("got ANSWER value %#v, want 42", got)
	}
}

func TestFixtureMembersMethods(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Members")
	cp := constantPoolOf(t, cf)

	methods := map[string]struct {
		access     []string
		params     []string
		returnType string
	}{
		"<init>":     {[]string{"ACC_PUBLIC"}, []string{"Ljava/lang/String;"}, "V"},
		"greet":      {[]string{"ACC_PUBLIC"}, []string{"Ljava/lang/String;"}, "Ljava/lang/String;"},
		"count":      {[]string{"ACC_PUBLIC", "ACC_STATIC", "ACC_VARARGS"}, []string{"[Ljava/lang/String;"}, "I"},
		"lock":       {[]string{"ACC_PRIVATE", "ACC_SYNCHRONIZED"}, nil, "V"},
		"nativeCall": {[]string{"ACC_PROTECTED", "ACC_NATIVE"}, nil, "V"},
		"compute":    {[]string{"ACC_PUBLIC", "ACC_FINAL"}, []string{"I", "J", "F", "D", "C", "B", "S", "Z", "Ljava/lang/Object;"}, "D"},
	}
	for name, want := range methods {
		m := findMethod(t, cs, name)
		if !reflect.DeepEqual(m.Access, want.access) || !reflect.DeepEqual(m.ParamsTypes, want.params) || m.ReturnType != want.returnType {
			t.Errorf("method %s: got %v %v %s, want %v %v %s", name, m.Access, m.ParamsTypes, m.ReturnType, want.access, want.params, want.returnType)
		}
	}
	greet := findMethod(t, cs, "greet")
	parameters := attributeOf[MethodParameters](t, greet.Attributes)
	if parameters.MethodParametersCount != 1 ||
		cp[parameters.MethodParameters[0].NameIndex] != Utf8("prefix") {
		t.Errorf("got greet parameters %+v, want prefix", parameters)
	}

	lines := attributeOf[LineNumberTable](t, codeOf(t, greet).Attributes)
	want := []LineNumberTableEntry{{StartPc: 0, LineNumber: 14}}
	if !reflect.DeepEqual(lines.LineNumberTable, want) {
		t.Errorf("got greet lines %+v, want %+v", lines.LineNumberTable, want)
	}
	if hasAttribute[Code](findMethod(t, cs, "nativeCall").Attributes) {
		t.Errorf("native method must not have a Code attribute")
	}
}

func TestFixtureInterface(t *testing.T) {
	cs := fixture(t, "testcases/InterfaceType")

	if want := []string{"ACC_PUBLIC", "ACC_INTERFACE", "ACC_ABSTRACT"}; !reflect.DeepEqual(cs.Access, want) {
		t.Fatalf("got class flags %v, want %v", cs.Access, want)
	}
	if f := findField(t, cs, "UNIT"); !reflect.DeepEqual(f.Access, []string{"ACC_PUBLIC", "ACC_STATIC", "ACC_FINAL"}) {
		t.Errorf("got UNIT flags %v", f.Access)
	}

	methods := map[string][]string{
		"area":     {"ACC_PUBLIC", "ACC_ABSTRACT"},
		"describe": {"ACC_PUBLIC"},
		"unit":     {"ACC_PUBLIC", "ACC_STATIC"},
		"twice":    {"ACC_PRIVATE"},
	}
	for name, want := range methods {
		if m := findMethod(t, cs, name); !reflect.DeepEqual(m.Access, want) {
			t.Errorf("method %s: got %v, want %v", name, m.Access, want)
		}
	}
	if hasAttribute[Code](findMethod(t, cs, "area").Attributes) {
		t.Errorf("abstract method must not have a Code attribute")
	}
}

func TestFixtureConstants(t *testing.T) {
	cs := fixture(t, "testcases/Constants")

	if !hasAttribute[ConstantValue](findField(t, cs, "FIELD").Attributes) {
		t.Errorf("missing ConstantValue attribute on FIELD")
	}
	checkInstructions(t, cs, map[string][]interface{}{
		"intConstant":    {Ldc{Value: int32(100000)}, Ireturn{}},
		"floatConstant":  {Ldc{Value: float32(3.25)}, Freturn{}},
		"longConstant":   {Ldc2W{Value: int64(1234567890123)}, Lreturn{}},
		"doubleConstant": {Ldc2W{Value: float64(2.5)}, Dreturn{}},
		"stringConstant": {Ldc{Value: "constant"}, Areturn{}},
		"unicodeConstant": {
			Ldc{Value: "é\x00€😀"},
			Areturn{},
		},
		"unpairedSurrogate": {Ldc{Value: "\xED\xA0\x80"}, Areturn{}},
		"classConstant":     {Ldc{Value: Class("java/lang/String")}, Areturn{}},
		"byteConstant":      {Bipush{Byte: -100}, Ireturn{}},
		"shortConstant":     {Sipush{Short: 1000}, Ireturn{}},
		"smallLong":         {Lconst1{}, Lreturn{}},
	})
}

func TestFixtureManyConstants(t *testing.T) {
	code := codeOf(t, findMethod(t, fixture(t, "testcases/ManyConstants"), "all")).Code

	ldcW := 0
	for _, instr := range code {
		if _, ok := instr.(LdcW); ok {
			ldcW++
		}
	}
	if ldcW != 176 {
		t.Errorf("got %d ldc_w instructions, want 176", ldcW)
	}
	if !reflect.DeepEqual(code[4], Ldc{Value: "c0"}) {
		t.Errorf("got %#v, want ldc \"c0\"", code[4])
	}
	if !reflect.DeepEqual(code[len(code)-3], LdcW{Value: "c299"}) {
		t.Errorf("got %#v, want ldc_w \"c299\"", code[len(code)-3])
	}
}

func TestFixtureInvocations(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Invocations")

	toString := Methodref{Class: "java/lang/Object", Name: "toString", Type: "()Ljava/lang/String;"}
	total := Fieldref{Class: "testcases/Invocations", Name: "total", Type: "I"}
	count := Fieldref{Class: "testcases/Invocations", Name: "count", Type: "I"}

	if want := []string{"testcases/Greeter"}; !reflect.DeepEqual(cs.Interfaces, want) {
		t.Fatalf("got interfaces %v, want %v", cs.Interfaces, want)
	}
	checkInstructions(t, cs, map[string][]interface{}{
		"<init>": {
			Aload0{},
			Invokespecial{Methodref: Methodref{Class: "java/lang/Object", Name: "<init>", Type: "()V"}},
			Return{},
		},
		"fields": {
			Aload0{}, Getstatic{Fieldref: total}, Putfield{Fieldref: count},
			Aload0{}, Getfield{Fieldref: count}, Putstatic{Fieldref: total},
			Aload0{}, Getfield{Fieldref: count}, Ireturn{},
		},
		"virtualCall": {Aload0{}, Invokevirtual{Methodref: toString}, Areturn{}},
		"superCall":   {Aload0{}, Invokespecial{Methodref: toString}, Areturn{}},
		"staticCall": {
			IconstM1{},
			Invokestatic{Methodref: Methodref{Class: "java/lang/Math", Name: "abs", Type: "(I)I"}},
			Ireturn{},
		},
		"interfaceCall": {
			Aload1{},
			Invokeinterface{InterfaceMethodref: InterfaceMethodref{Class: "java/util/List", Name: "size", Type: "()I"}, Count: 1},
			Ireturn{},
		},
		"staticInterfaceCall": {
			Invokestatic{Methodref: Methodref{Class: "java/util/Comparator", Name: "naturalOrder", Type: "()Ljava/util/Comparator;"}, IsInterface: true},
			Areturn{},
		},
		"defaultSuperCall": {
			Aload0{},
			Invokespecial{Methodref: Methodref{Class: "testcases/Greeter", Name: "greet", Type: "()Ljava/lang/String;"}, IsInterface: true},
			Areturn{},
		},
		"lambda": {
			Invokedynamic{InvokeDynamic: InvokeDynamic{
				BootstrapIndex: 0,
				Name:           "get",
				Type:           "()Ljava/util/function/Supplier;",
			}},
			Areturn{},
		},
	})
	if !hasAttribute[BootstrapMethods](cs.Attributes) {
		t.Errorf("missing BootstrapMethods attribute")
	}

	cp, err := cf.GetConstantPool()
	if err != nil {
		t.Fatalf("GetConstantPool failed: %v", err)
	}
	lambdaConstants := map[interface{}]bool{}
	for _, value := range cp {
		switch value.(type) {
		case MethodHandle, MethodType:
			lambdaConstants[value] = true
		}
	}
	want := map[interface{}]bool{
		MethodType("()Ljava/lang/Object;"): true,
		MethodType("()Ljava/lang/String;"): true,
		MethodHandle{Kind: "invokeStatic", Class: "testcases/Invocations", Name: "lambda$lambda$0", Type: "()Ljava/lang/String;"}: true,
		MethodHandle{
			Kind:  "invokeStatic",
			Class: "java/lang/invoke/LambdaMetafactory",
			Name:  "metafactory",
			Type:  "(Ljava/lang/invoke/MethodHandles$Lookup;Ljava/lang/String;Ljava/lang/invoke/MethodType;Ljava/lang/invoke/MethodType;Ljava/lang/invoke/MethodHandle;Ljava/lang/invoke/MethodType;)Ljava/lang/invoke/CallSite;",
		}: true,
	}
	if !reflect.DeepEqual(lambdaConstants, want) {
		t.Errorf("got method handles and types %#v\nwant %#v", lambdaConstants, want)
	}
}

func TestFixtureBootstrapMethods(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Invocations")
	cp := constantPoolOf(t, cf)

	methods := attributeOf[BootstrapMethods](t, cs.Attributes).BootstrapMethods
	if len(methods) == 0 {
		t.Fatalf("got no bootstrap method")
	}
	handle, ok := cp[methods[0].MethodRefIndex].(MethodHandle)
	if !ok || handle.Name != "metafactory" ||
		methods[0].ArgumentsCount != 3 ||
		cp[methods[0].Arguments[0]] != MethodType("()Ljava/lang/Object;") {
		t.Errorf("got bootstrap method %+v, handle %#v", methods[0], handle)
	}
}

func TestFixtureSwitches(t *testing.T) {
	cs := fixture(t, "testcases/Switches")

	if got, want := codeOf(t, findMethod(t, cs, "tableSwitch")).Code[1], (Tableswitch{Default: 33, Low: 0, High: 2, Offsets: []int32{27, 29, 31}}); !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}

	pairs := []struct{ Match, Offset int32 }{{10, 35}, {50, 38}, {100, 41}}
	if got, want := codeOf(t, findMethod(t, cs, "lookupSwitch")).Code[1], (Lookupswitch{Default: 44, Pairs: pairs}); !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}

	var switches []Lookupswitch
	var calls []string
	for _, instr := range codeOf(t, findMethod(t, cs, "stringSwitch")).Code {
		switch i := instr.(type) {
		case Lookupswitch:
			switches = append(switches, i)
		case Invokevirtual:
			calls = append(calls, i.Class+"."+i.Name)
		}
	}
	want := []Lookupswitch{
		{Default: 53, Pairs: []struct{ Match, Offset int32 }{{92909918, 28}, {105858401, 42}}},
		{Default: 30, Pairs: []struct{ Match, Offset int32 }{{0, 26}, {1, 28}}},
	}
	if !reflect.DeepEqual(switches, want) {
		t.Errorf("got %#v, want %#v", switches, want)
	}
	if want := []string{"java/lang/String.hashCode", "java/lang/String.equals", "java/lang/String.equals"}; !reflect.DeepEqual(calls, want) {
		t.Errorf("got calls %v, want %v", calls, want)
	}
}

func TestFixtureArrays(t *testing.T) {
	cs := fixture(t, "testcases/ArrayOps")

	checkInstructions(t, cs, map[string][]interface{}{
		"ints":    {Iload0{}, Newarray{Type: 10}, Areturn{}},
		"strings": {Iload0{}, Anewarray("java/lang/String"), Areturn{}},
		"matrix":  {Iload0{}, Iload1{}, Multianewarray{Class: "[[I", Dimension: 2}, Areturn{}},
		"jagged":  {Iload0{}, Anewarray("[Ljava/lang/String;"), Areturn{}},
		"length":  {Aload0{}, Arraylength{}, Ireturn{}},
	})

	if m := findMethod(t, cs, "length"); !reflect.DeepEqual(m.ParamsTypes, []string{"[[I"}) || m.ReturnType != "I" {
		t.Errorf("length: got %v %s", m.ParamsTypes, m.ReturnType)
	}
	if m := findMethod(t, cs, "jagged"); m.ReturnType != "[[Ljava/lang/String;" {
		t.Errorf("jagged: got return type %s", m.ReturnType)
	}
}

func TestFixtureTypeChecks(t *testing.T) {
	cs := fixture(t, "testcases/TypeChecks")

	checkInstructions(t, cs, map[string][]interface{}{
		"isString": {Aload0{}, Instanceof("java/lang/String"), Ireturn{}},
		"cast":     {Aload0{}, Checkcast("java/lang/String"), Areturn{}},
		"locked": {
			Aload0{}, Dup{}, Astore1{}, Monitorenter{},
			Aload0{}, Invokevirtual{Methodref: Methodref{Class: "java/lang/Object", Name: "notify", Type: "()V"}},
			Aload1{}, Monitorexit{}, Goto{Offset: 8},
			Astore2{}, Aload1{}, Monitorexit{}, Aload2{}, Athrow{},
			Return{},
		},
		"fail": {
			New("java/lang/IllegalStateException"), Dup{},
			Invokespecial{Methodref: Methodref{Class: "java/lang/IllegalStateException", Name: "<init>", Type: "()V"}},
			Athrow{},
		},
	})

	want := []ExceptionTableEntry{{StartPc: 4, EndPc: 10, HandlerPc: 13}, {StartPc: 13, EndPc: 16, HandlerPc: 13}}
	if got := codeOf(t, findMethod(t, cs, "locked")).ExceptionTable; !reflect.DeepEqual(got, want) {
		t.Errorf("got exception table %+v, want %+v", got, want)
	}
}

func TestFixtureWideLocals(t *testing.T) {
	code := codeOf(t, findMethod(t, fixture(t, "testcases/WideLocals"), "wide")).Code

	found := false
	for _, instr := range code {
		if instr == (Wide{OpCode: 0x36, LocalIndex: 256}) {
			found = true
		}
	}
	if !found {
		t.Errorf("missing wide istore 256")
	}

	want := []interface{}{
		Wide{OpCode: 0x84, LocalIndex: 259, Const: -2},
		Wide{OpCode: 0x84, LocalIndex: 260, Const: 1},
		Wide{OpCode: 0x15, LocalIndex: 260},
		Ireturn{},
	}
	if got := code[len(code)-4:]; !reflect.DeepEqual(got, want) {
		t.Errorf("got %#v, want %#v", got, want)
	}
}

func TestFixtureExceptions(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Exceptions")
	cp := constantPoolOf(t, cf)

	declares := findMethod(t, cs, "declares").Attributes
	thrown := attributeOf[Exceptions](t, declares).ExceptionIndexTable
	wantThrown := []interface{}{
		Class("java/io/IOException"),
		Class("java/lang/InterruptedException"),
	}
	if got := constants(cp, thrown); !reflect.DeepEqual(got, wantThrown) {
		t.Errorf("got thrown exceptions %v, want %v", got, wantThrown)
	}

	frames := attributeOf[StackMapTable](
		t,
		codeOf(t, findMethod(t, cs, "catches")).Attributes,
	).Entries
	if len(frames) != 2 ||
		frames[0].FrameType != 74 || frames[0].OffsetDelta != 10 ||
		cp[frames[0].StackItems[0].Value] !=
			Class("java/lang/NumberFormatException") ||
		frames[1].FrameType != 71 || frames[1].OffsetDelta != 7 ||
		cp[frames[1].StackItems[0].Value] != Class("java/lang/Throwable") {
		t.Errorf("got stack map frames %+v", frames)
	}

	table := codeOf(t, findMethod(t, cs, "catches")).ExceptionTable
	if len(table) != 4 {
		t.Fatalf("got %d exception table entries, want 4: %+v", len(table), table)
	}
	if cp[table[0].CatchType] != Class("java/lang/NumberFormatException") {
		t.Errorf("got catch type %#v, want java/lang/NumberFormatException", cp[table[0].CatchType])
	}
	table[0].CatchType = 0
	want := []ExceptionTableEntry{
		{StartPc: 0, EndPc: 5, HandlerPc: 10},
		{StartPc: 0, EndPc: 5, HandlerPc: 18},
		{StartPc: 10, EndPc: 13, HandlerPc: 18},
		{StartPc: 18, EndPc: 20, HandlerPc: 18},
	}
	if !reflect.DeepEqual(table, want) {
		t.Errorf("got exception table %+v, want %+v", table, want)
	}
}

func TestFixtureAnnotations(t *testing.T) {
	cs := fixture(t, "testcases/Annotations")

	targets := map[string][]Attribute{
		"class":  cs.Attributes,
		"field":  findField(t, cs, "field").Attributes,
		"method": findMethod(t, cs, "method").Attributes,
	}
	for target, attrs := range targets {
		if !hasAttribute[RuntimeVisibleAnnotations](attrs) || !hasAttribute[RuntimeInvisibleAnnotations](attrs) {
			t.Errorf("%s: missing visible or invisible annotations", target)
		}
	}

	attrs := targets["method"]
	if !hasAttribute[RuntimeVisibleParameterAnnotations](attrs) || !hasAttribute[RuntimeInvisibleParameterAnnotations](attrs) {
		t.Errorf("method: missing visible or invisible parameter annotations")
	}
}

func TestFixtureAnnotationValues(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Annotations")
	cp := constantPoolOf(t, cf)

	attrs := findMethod(t, cs, "values").Attributes
	annotation := attributeOf[RuntimeVisibleAnnotations](t, attrs).Annotations[0]
	if cp[annotation.TypeIndex] != Utf8("Ltestcases/Values;") {
		t.Fatalf("got annotation type %#v", cp[annotation.TypeIndex])
	}

	got := map[interface{}]interface{}{}
	for _, pair := range annotation.ElementValuePairs {
		got[cp[pair.ElementNameIndex]] = resolveElementValue(cp, pair.Value)
	}
	want := map[interface{}]interface{}{
		Utf8("number"): int32(7),
		Utf8("text"):   Utf8("seven"),
		Utf8("policy"): []interface{}{
			Utf8("Ljava/lang/annotation/RetentionPolicy;"),
			Utf8("SOURCE"),
		},
		Utf8("type"):   Utf8("Ljava/lang/String;"),
		Utf8("nested"): Utf8("Ltestcases/Visible;"),
		Utf8("array"):  []interface{}{int64(1), int64(2)},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got annotation values %v, want %v", got, want)
	}
}

func TestFixtureAnnotationDefault(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Values")
	cp := constantPoolOf(t, cf)

	text := findMethod(t, cs, "text").Attributes
	value := attributeOf[AnnotationDefault](t, text).DefaultValue
	if value.Tag != 's' || cp[value.Value] != Utf8("none") {
		t.Errorf("got default value %+v, want \"none\"", value)
	}
	if hasAttribute[AnnotationDefault](findMethod(t, cs, "number").Attributes) {
		t.Errorf("number must not have a default value")
	}
}

func TestFixtureTypeAnnotations(t *testing.T) {
	cf, cs := openFixture(t, "testcases/TypeAnnotations")
	cp := constantPoolOf(t, cf)

	typed := func(targetType uint8, info TargetInfo) TypeAnnotation {
		return TypeAnnotation{TargetType: targetType, TargetInfo: info}
	}
	convert := findMethod(t, cs, "convert")
	cases := map[string]struct {
		got  []TypeAnnotation
		want []TypeAnnotation
	}{
		"class": {
			attributeOf[RuntimeVisibleTypeAnnotations](
				t,
				cs.Attributes,
			).Annotations,
			[]TypeAnnotation{
				typed(0x10, TargetInfo{}),
				typed(0x00, TargetInfo{}),
			},
		},
		"field": {
			attributeOf[RuntimeVisibleTypeAnnotations](
				t,
				findField(t, cs, "names").Attributes,
			).Annotations,
			[]TypeAnnotation{{
				TargetType: 0x13,
				TargetPath: TypePath{
					PathLength: 1,
					Path:       []TypePathEntry{{TypePathKind: 3}},
				},
			}},
		},
		"method": {
			attributeOf[RuntimeVisibleTypeAnnotations](
				t,
				convert.Attributes,
			).Annotations,
			[]TypeAnnotation{
				typed(0x17, TargetInfo{}),
				typed(0x16, TargetInfo{}),
			},
		},
		"code": {
			attributeOf[RuntimeVisibleTypeAnnotations](
				t,
				codeOf(t, convert).Attributes,
			).Annotations,
			[]TypeAnnotation{
				typed(0x47, TargetInfo{Offset: 1}),
				typed(0x40, TargetInfo{
					TableLength: 1,
					Table: []LocalVarTargetEntry{
						{StartPc: 5, Length: 2, Index: 2},
					},
				}),
			},
		},
	}
	for target, c := range cases {
		for i := range c.got {
			if cp[c.got[i].TypeIndex] != Utf8("Ltestcases/Typed;") {
				t.Errorf("%s: got type %#v", target, cp[c.got[i].TypeIndex])
			}
			c.got[i].TypeIndex = 0
		}
		if !reflect.DeepEqual(c.got, c.want) {
			t.Errorf("%s: got %+v, want %+v", target, c.got, c.want)
		}
	}

	hidden := attributeOf[RuntimeInvisibleTypeAnnotations](
		t,
		convert.Attributes,
	).Annotations
	if len(hidden) != 1 || hidden[0].TargetType != 0x14 ||
		cp[hidden[0].TypeIndex] != Utf8("Ltestcases/Hidden;") {
		t.Errorf("got invisible type annotations %+v", hidden)
	}
}

func resolveElementValue(cp ConstantPool, value ElementValue) interface{} {
	switch value.Tag {
	case 'e':
		return []interface{}{
			cp[value.EnumValue.TypeNameIndex],
			cp[value.EnumValue.ConstNameIndex],
		}
	case '@':
		return cp[value.AnnotationValue.TypeIndex]
	case '[':
		var values []interface{}
		for _, v := range value.ArrayValue.Values {
			values = append(values, resolveElementValue(cp, v))
		}

		return values
	default:
		return cp[value.Value]
	}
}

func TestFixtureGenerics(t *testing.T) {
	cf, cs := openFixture(t, "testcases/Generics")
	cp := constantPoolOf(t, cf)

	cases := map[string]struct {
		got  Signature
		want Signature
	}{
		"class":  {signatureOf(cs.Attributes), "<T:Ljava/lang/Number;>Ljava/lang/Object;"},
		"field":  {signatureOf(findField(t, cs, "value").Attributes), "TT;"},
		"method": {signatureOf(findMethod(t, cs, "process").Attributes), "<U::Ljava/lang/Comparable<TU;>;>(Ljava/util/List<TU;>;TT;)Ljava/util/List<TU;>;"},
	}
	for target, c := range cases {
		if c.got != c.want {
			t.Errorf("%s: got signature %q, want %q", target, c.got, c.want)
		}
	}

	code := codeOf(t, findMethod(t, cs, "process"))
	types := attributeOf[LocalVariableTypeTable](t, code.Attributes)
	input := types.LocalVariableTypeTable[1]
	if cp[input.NameIndex] != Utf8("input") ||
		cp[input.SignatureIndex] != Utf8("Ljava/util/List<TU;>;") ||
		input.Index != 1 {
		t.Errorf("got local variable type %+v, want input", input)
	}
}

func TestFixtureNestedClasses(t *testing.T) {
	cf, outer := openFixture(t, "testcases/NestedClasses")
	cp := constantPoolOf(t, cf)
	if !hasAttribute[InnerClasses](outer.Attributes) {
		t.Errorf("outer class: missing InnerClasses attribute")
	}
	members := attributeOf[NestMembers](t, outer.Attributes).ClassIndex
	wantMembers := []interface{}{
		Class("testcases/NestedClasses$Nested"),
		Class("testcases/NestedClasses$Inner"),
		Class("testcases/NestedClasses$1"),
		Class("testcases/NestedClasses$1Local"),
	}
	if got := constants(cp, members); !reflect.DeepEqual(got, wantMembers) {
		t.Errorf("got nest members %v, want %v", got, wantMembers)
	}

	cf, inner := openFixture(t, "testcases/NestedClasses$Inner")
	cp = constantPoolOf(t, cf)
	host := attributeOf[NestHost](t, inner.Attributes)
	if inner.ThisClass != "testcases/NestedClasses$Inner" ||
		cp[host.HostClassIndex] != Class("testcases/NestedClasses") {
		t.Errorf("inner class: got %s, NestHost %#v",
			inner.ThisClass,
			cp[host.HostClassIndex],
		)
	}
	if f := findField(t, inner, "this$0"); !reflect.DeepEqual(f.Access, []string{"ACC_FINAL", "ACC_SYNTHETIC"}) || f.Type != "Ltestcases/NestedClasses;" {
		t.Errorf("this$0: got %v %s", f.Access, f.Type)
	}
	if m := findMethod(t, inner, "outer"); m.Access != nil {
		t.Errorf("outer: got flags %v, want none", m.Access)
	}

	if nested := fixture(t, "testcases/NestedClasses$Nested"); nested.ThisClass != "testcases/NestedClasses$Nested" {
		t.Errorf("nested class: got %s", nested.ThisClass)
	}

	enclosing := map[string]string{
		"testcases/NestedClasses$1Local": "local",
		"testcases/NestedClasses$1":      "anonymous",
	}
	for name, method := range enclosing {
		cf, cs := openFixture(t, name)
		cp := constantPoolOf(t, cf)
		attr := attributeOf[EnclosingMethod](t, cs.Attributes)
		want := NameAndType{Name: method, Type: "()Ljava/lang/Runnable;"}
		if cp[attr.ClassIndex] != Class("testcases/NestedClasses") ||
			cp[attr.MethodIndex] != want {
			t.Errorf("%s: got enclosing method %#v %#v",
				name,
				cp[attr.ClassIndex],
				cp[attr.MethodIndex],
			)
		}
	}
}

func TestFixtureEnum(t *testing.T) {
	cs := fixture(t, "testcases/EnumType")

	if want := []string{"ACC_PUBLIC", "ACC_FINAL", "ACC_SUPER", "ACC_ENUM"}; !reflect.DeepEqual(cs.Access, want) || cs.SuperClass != "java/lang/Enum" {
		t.Fatalf("got %v extends %s", cs.Access, cs.SuperClass)
	}
	if got, want := signatureOf(cs.Attributes), Signature("Ljava/lang/Enum<Ltestcases/EnumType;>;"); got != want {
		t.Errorf("got signature %q, want %q", got, want)
	}

	fields := map[string][]string{
		"FIRST":   {"ACC_PUBLIC", "ACC_STATIC", "ACC_FINAL", "ACC_ENUM"},
		"SECOND":  {"ACC_PUBLIC", "ACC_STATIC", "ACC_FINAL", "ACC_ENUM"},
		"$VALUES": {"ACC_PRIVATE", "ACC_STATIC", "ACC_FINAL", "ACC_SYNTHETIC"},
	}
	for name, want := range fields {
		if f := findField(t, cs, name); !reflect.DeepEqual(f.Access, want) {
			t.Errorf("field %s: got %v, want %v", name, f.Access, want)
		}
	}
	if m := findMethod(t, cs, "$values"); !reflect.DeepEqual(m.Access, []string{"ACC_PRIVATE", "ACC_STATIC", "ACC_SYNTHETIC"}) {
		t.Errorf("$values: got %v", m.Access)
	}
}

func TestFixtureSealed(t *testing.T) {
	cf, cs := openFixture(t, "testcases/SealedType")
	cp := constantPoolOf(t, cf)
	permitted := attributeOf[PermittedSubclasses](t, cs.Attributes)
	wantPermitted := []interface{}{
		Class("testcases/SealedType$First"),
		Class("testcases/SealedType$Second"),
	}
	got := constants(cp, permitted.SubclassIndex)
	if !reflect.DeepEqual(got, wantPermitted) {
		t.Errorf("got permitted subclasses %v, want %v", got, wantPermitted)
	}

	children := map[string][]string{
		"testcases/SealedType$First":  {"ACC_PUBLIC", "ACC_FINAL", "ACC_SUPER"},
		"testcases/SealedType$Second": {"ACC_PUBLIC", "ACC_SUPER"},
	}
	for name, want := range children {
		if cs := fixture(t, name); !reflect.DeepEqual(cs.Access, want) || cs.SuperClass != "testcases/SealedType" {
			t.Errorf("%s: got %v extends %s", name, cs.Access, cs.SuperClass)
		}
	}
}

func TestFixtureRecord(t *testing.T) {
	cf, cs := openFixture(t, "testcases/RecordType")
	cp := constantPoolOf(t, cf)

	if want := []string{"ACC_PUBLIC", "ACC_FINAL", "ACC_SUPER"}; !reflect.DeepEqual(cs.Access, want) || cs.SuperClass != "java/lang/Record" {
		t.Fatalf("got %v extends %s", cs.Access, cs.SuperClass)
	}

	var components []interface{}
	for _, c := range attributeOf[Record](t, cs.Attributes).Components {
		components = append(components, []interface{}{
			cp[c.NameIndex],
			cp[c.DescriptorIndex],
			signatureOf(c.Attributes),
		})
	}
	wantComponents := []interface{}{
		[]interface{}{Utf8("x"), Utf8("I"), Signature("")},
		[]interface{}{Utf8("y"), Utf8("Ljava/lang/String;"), Signature("")},
		[]interface{}{
			Utf8("z"),
			Utf8("Ljava/util/List;"),
			Signature("Ljava/util/List<Ljava/lang/String;>;"),
		},
	}
	if !reflect.DeepEqual(components, wantComponents) {
		t.Errorf("got components %v, want %v", components, wantComponents)
	}
	for name, typ := range map[string]string{"x": "I", "y": "Ljava/lang/String;"} {
		if f := findField(t, cs, name); !reflect.DeepEqual(f.Access, []string{"ACC_PRIVATE", "ACC_FINAL"}) || f.Type != typ {
			t.Errorf("field %s: got %v %s", name, f.Access, f.Type)
		}
	}
	for _, name := range []string{"toString", "hashCode", "equals"} {
		if m := findMethod(t, cs, name); !reflect.DeepEqual(m.Access, []string{"ACC_PUBLIC", "ACC_FINAL"}) {
			t.Errorf("method %s: got %v", name, m.Access)
		}
	}
}

func TestFixtureDeprecated(t *testing.T) {
	cs := fixture(t, "testcases/DeprecatedMembers")

	targets := map[string][]Attribute{
		"class":  cs.Attributes,
		"field":  findField(t, cs, "OLD").Attributes,
		"method": findMethod(t, cs, "old").Attributes,
	}
	for target, attrs := range targets {
		if !hasAttribute[Deprecated](attrs) {
			t.Errorf("%s: missing Deprecated attribute", target)
		}
	}
}

func TestFixtureModule(t *testing.T) {
	cf, cs := openFixture(t, "module-info")
	cp := constantPoolOf(t, cf)

	if !reflect.DeepEqual(cs.Access, []string{"ACC_MODULE"}) || cs.ThisClass != "module-info" || cs.SuperClass != "" {
		t.Fatalf("got %v %s extends %q", cs.Access, cs.ThisClass, cs.SuperClass)
	}

	module := attributeOf[ModuleInfo](t, cs.Attributes)
	if cp[module.NameIndex] != Module("testcases.module") {
		t.Errorf("got module name %#v", cp[module.NameIndex])
	}

	var requires []interface{}
	for _, require := range module.Requires {
		requires = append(requires, cp[require.NameIndex])
	}
	wantRequires := []interface{}{Module("java.base"), Module("java.logging")}
	if !reflect.DeepEqual(requires, wantRequires) {
		t.Errorf("got requires %v, want %v", requires, wantRequires)
	}

	export := module.Exports[0]
	open := module.Opens[0]
	provide := module.Provides[0]
	got := []interface{}{
		cp[export.PackageIndex],
		len(export.ToIndex),
		cp[open.PackageIndex],
		constants(cp, open.ToIndex),
		constants(cp, module.Uses),
		cp[provide.ClassIndex],
		constants(cp, provide.WithIndex),
	}
	want := []interface{}{
		Package("testcases"),
		0,
		Package("testcases"),
		[]interface{}{Module("java.base")},
		[]interface{}{Class("java/lang/Runnable")},
		Class("java/lang/Runnable"),
		[]interface{}{Class("testcases/Service")},
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got module directives %v, want %v", got, want)
	}
}
