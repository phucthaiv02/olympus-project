p='pkl-codegen-java/src/main/kotlin/org/pkl/codegen/java/JavaCodeGenerator.kt'
s=open(p,encoding='utf-8').read()
def rep(old,new,count=1):
    global s
    n=s.count(old)
    assert n==count,(old,n)
    s=s.replace(old,new)

rep('''    val isModuleClass = pClass == schema.moduleClass
    val javaPoetClassName = pClass.toJavaPoetName()
''','''    val isModuleClass = pClass == schema.moduleClass
    val javaPoetClassName = pClass.toJavaPoetName()
    val selfTypeVariable =
      if (pClass.hasSelfTypeParameter) {
        TypeVariableName.get(
          "T",
          ParameterizedTypeName.get(javaPoetClassName, TypeVariableName.get("T")),
        )
      } else null
    // the Java type that Pkl `this` and `module` types map to within this class
    val selfType: TypeName = selfTypeVariable ?: javaPoetClassName
    val javaPoetTypeName: TypeName =
      if (selfTypeVariable != null) ParameterizedTypeName.get(javaPoetClassName, selfTypeVariable)
      else javaPoetClassName
''')
rep('ParameterSpec.builder(property.type.toJavaPoetName(), propJavaName)','ParameterSpec.builder(property.type.toJavaPoetName(selfType), propJavaName)')
rep('''          .addStatement("\\$T other = (\\$T) obj", javaPoetClassName, javaPoetClassName)''',
'''          .addStatement("\\$T other = (\\$T) obj", wildcardTypeName, wildcardTypeName)''')
rep('''    fun generateEqualsMethod(): MethodSpec {
      val builder =''','''    fun generateEqualsMethod(): MethodSpec {
      val wildcardTypeName = pClass.toJavaPoetWildcardName()
      val builder =''')
rep('FieldSpec.builder(property.type.toJavaPoetName(), propertyName)','FieldSpec.builder(property.type.toJavaPoetName(selfType), propertyName)')
rep('.returns(propertyType.toJavaPoetName())','.returns(propertyType.toJavaPoetName(selfType))')
rep('''          .addParameter(property.type.toJavaPoetName(), propertyName)
          .returns(javaPoetClassName)''','''          .addParameter(property.type.toJavaPoetName(selfType), propertyName)
          .returns(javaPoetTypeName)''')
rep('''      codeBuilder.add("return new \\$T(", javaPoetClassName)''','''      codeBuilder.add(
        if (selfTypeVariable != null) "return new \\$T<>(" else "return new \\$T(",
        javaPoetClassName,
      )''')
rep('''      builder.addMethod(generateConstructor(isInstantiable))

      superclass?.let { builder.superclass(it.toJavaPoetName()) }''','''      selfTypeVariable?.let { builder.addTypeVariable(it) }

      builder.addMethod(generateConstructor(isInstantiable))

      superclass?.let {
        builder.superclass(
          if (it.hasSelfTypeParameter) ParameterizedTypeName.get(it.toJavaPoetName(), selfType)
          else it.toJavaPoetName()
        )
      }''')
rep('''  /** Generate `List<? extends Foo>` if `Foo` is `abstract` or `open`, to allow subclassing. */
  private fun PType.toJavaPoetTypeArgumentName(): TypeName {
    val baseName = toJavaPoetName(boxed = true)''','''  /**
   * Whether the Java class generated for this Pkl class declares a self type parameter (`class
   * Foo<T extends Foo<T>>`).
   *
   * This is the case for `abstract` and `open` classes whose properties, or the properties of whose
   * superclasses, refer to the `this` or `module` type.
   */
  private val PClass.hasSelfTypeParameter: Boolean
    get() =
      (isAbstract || isOpen) &&
        !info.isStandardLibraryClass &&
        (properties.values.any { !it.isHidden && it.type.refersToSelfType } ||
          superclass?.hasSelfTypeParameter == true)

  private val PType.refersToSelfType: Boolean
    get() =
      when (this) {
        PType.MODULE,
        PType.THIS -> true
        is PType.Nullable -> baseType.refersToSelfType
        is PType.Constrained -> baseType.refersToSelfType
        else -> typeArguments.any { it.refersToSelfType }
      }

  /** Generate `Foo<?>` if `Foo` has a self type parameter, and `Foo` otherwise. */
  private fun PClass.toJavaPoetWildcardName(): TypeName {
    val className = toJavaPoetName()
    return if (hasSelfTypeParameter) {
      ParameterizedTypeName.get(className, WildcardTypeName.subtypeOf(OBJECT))
    } else {
      className
    }
  }

  /** Generate `List<? extends Foo>` if `Foo` is `abstract` or `open`, to allow subclassing. */
  private fun PType.toJavaPoetTypeArgumentName(selfType: TypeName): TypeName {
    val baseName = toJavaPoetName(selfType, boxed = true)''')
rep('''  private fun PType.toJavaPoetName(nullable: Boolean = false, boxed: Boolean = false): TypeName =
    when (this) {
      PType.UNKNOWN -> OBJECT.nullableIf(nullable)
      PType.NOTHING -> TypeName.VOID
      PType.MODULE,
      PType.THIS ->
        // TODO: support self types: `class Foo<T extends Foo<T>>`
        throw JavaCodeGeneratorException(
          "Pkl `${this}` types are not supported by the Java code generator."
        )''','''  /**
   * Returns the Java type for this Pkl type.
   *
   * [selfType] is the Java type that Pkl `this` and `module` types map to, which depends on the
   * class that this Pkl type occurs in.
   */
  private fun PType.toJavaPoetName(
    selfType: TypeName,
    nullable: Boolean = false,
    boxed: Boolean = false,
  ): TypeName =
    when (this) {
      PType.UNKNOWN -> OBJECT.nullableIf(nullable)
      PType.NOTHING -> TypeName.VOID
      PType.MODULE,
      PType.THIS -> selfType.nullableIf(nullable)''')
rep('typeArguments[0].toJavaPoetTypeArgumentName()','typeArguments[0].toJavaPoetTypeArgumentName(selfType)',5)
rep('typeArguments[1].toJavaPoetTypeArgumentName()','typeArguments[1].toJavaPoetTypeArgumentName(selfType)',2)
rep('!classInfo.isStandardLibraryClass -> pClass.toJavaPoetName().nullableIf(nullable)','!classInfo.isStandardLibraryClass -> pClass.toJavaPoetWildcardName().nullableIf(nullable)')
rep('''      is PType.Nullable -> baseType.toJavaPoetName(nullable = true, boxed = true)
      is PType.Constrained -> baseType.toJavaPoetName(nullable = nullable, boxed = boxed)''','''      is PType.Nullable -> baseType.toJavaPoetName(selfType, nullable = true, boxed = true)
      is PType.Constrained -> baseType.toJavaPoetName(selfType, nullable = nullable, boxed = boxed)''')
rep('aliasedType.toJavaPoetName(nullable)','aliasedType.toJavaPoetName(selfType, nullable)')
open(p,'w',encoding='utf-8',newline='\n').write(s)
