p='pkl-codegen-kotlin/src/main/kotlin/org/pkl/codegen/kotlin/KotlinCodeGenerator.kt'
s=open(p,encoding='utf-8').read()
def rep(old,new,count=1):
    global s
    n=s.count(old)
    assert n==count,(old,n)
    s=s.replace(old,new)

rep('''    val kotlinPoetClassName = pClass.toKotlinPoetName()
    val superclass =''','''    val kotlinPoetClassName = pClass.toKotlinPoetName()
    val selfTypeVariable =
      if (pClass.hasSelfTypeParameter) {
        TypeVariableName("T", kotlinPoetClassName.parameterizedBy(TypeVariableName("T")))
      } else null
    // the Kotlin type that Pkl `this` and `module` types map to within this class
    val selfType: TypeName = selfTypeVariable ?: kotlinPoetClassName
    val kotlinPoetTypeName: TypeName =
      if (selfTypeVariable != null) kotlinPoetClassName.parameterizedBy(selfTypeVariable)
      else kotlinPoetClassName
    val superclass =''')
rep('builder.addParameter(name, property.type.toKotlinPoetName())','builder.addParameter(name, property.type.toKotlinPoetName(selfType))')
rep('val methodBuilder = FunSpec.builder("copy").returns(kotlinPoetClassName)','val methodBuilder = FunSpec.builder("copy").returns(kotlinPoetTypeName)')
rep('ParameterSpec.builder(name, property.type.toKotlinPoetName())','ParameterSpec.builder(name, property.type.toKotlinPoetName(selfType))')
rep('''          .addStatement("other as %T", kotlinPoetClassName)''','''          .addStatement("other as %T", pClass.toKotlinPoetStarName())''')
rep('val typeName = property.type.toKotlinPoetName()','val typeName = property.type.toKotlinPoetName(selfType)')
rep('''      if (pClass.isAbstract) {
        builder.addModifiers(KModifier.ABSTRACT)
      } else if (pClass.isOpen) {
        builder.addModifiers(KModifier.OPEN)
      }

      superclass?.let { superclass ->
        val superclassName = superclass.toKotlinPoetName()
        builder.superclass(superclassName)''','''      if (pClass.isAbstract) {
        builder.addModifiers(KModifier.ABSTRACT)
      } else if (pClass.isOpen) {
        builder.addModifiers(KModifier.OPEN)
      }

      selfTypeVariable?.let { builder.addTypeVariable(it) }

      superclass?.let { superclass ->
        val superclassName =
          if (superclass.hasSelfTypeParameter) {
            superclass.toKotlinPoetName().parameterizedBy(selfType)
          } else {
            superclass.toKotlinPoetName()
          }
        builder.superclass(superclassName)''')
rep('TypeAliasSpec.builder(typeAlias.simpleName, typeAlias.aliasedType.toKotlinPoetName())','TypeAliasSpec.builder(typeAlias.simpleName, typeAlias.aliasedType.toKotlinPoetName(null))')
rep('''  private fun PType.toKotlinPoetName(): TypeName =
    when (this) {
      PType.UNKNOWN -> ANY_NULL
      PType.NOTHING -> NOTHING
      PType.MODULE,
      PType.THIS ->
        // TODO: support self types: `class Foo<T extends Foo<T>>`
        throw KotlinCodeGeneratorException(
          "Pkl `${this}` types are not supported by the Kotlin code generator."
        )''','''  /**
   * Whether the Kotlin class generated for this Pkl class declares a self type parameter (`class
   * Foo<T : Foo<T>>`).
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

  /** Generate `Foo<*>` if `Foo` has a self type parameter, and `Foo` otherwise. */
  private fun PClass.toKotlinPoetStarName(): TypeName {
    val className = toKotlinPoetName()
    return if (hasSelfTypeParameter) className.parameterizedBy(STAR) else className
  }

  /**
   * Returns the Kotlin type for this Pkl type.
   *
   * [selfType] is the Kotlin type that Pkl `this` and `module` types map to, which depends on the
   * class that this Pkl type occurs in. It is `null` outside of classes (for example, in type
   * aliases), where Pkl does not allow these types.
   */
  private fun PType.toKotlinPoetName(selfType: TypeName?): TypeName =
    when (this) {
      PType.UNKNOWN -> ANY_NULL
      PType.NOTHING -> NOTHING
      PType.MODULE,
      PType.THIS -> selfType ?: throw AssertionError("Encountered `$this` type outside of a class")''')
rep('typeArguments[0].toKotlinPoetName()','typeArguments[0].toKotlinPoetName(selfType)',5)
rep('typeArguments[1].toKotlinPoetName()','typeArguments[1].toKotlinPoetName(selfType)',2)
rep('!classInfo.isStandardLibraryClass -> pClass.toKotlinPoetName()','!classInfo.isStandardLibraryClass -> pClass.toKotlinPoetStarName()')
rep('''      is PType.Nullable -> baseType.toKotlinPoetName().copy(nullable = true)
      is PType.Constrained -> baseType.toKotlinPoetName()''','''      is PType.Nullable -> baseType.toKotlinPoetName(selfType).copy(nullable = true)
      is PType.Constrained -> baseType.toKotlinPoetName(selfType)''')
rep('else -> className.parameterizedBy(*typeArguments.toKotlinPoet())','else -> className.parameterizedBy(*typeArguments.toKotlinPoet(selfType))')
rep('''  private fun List<PType>.toKotlinPoet(): Array<TypeName> =
    map { it.toKotlinPoetName() }.toTypedArray()''','''  private fun List<PType>.toKotlinPoet(selfType: TypeName?): Array<TypeName> =
    map { it.toKotlinPoetName(selfType) }.toTypedArray()''')
open(p,'w',encoding='utf-8',newline='\n').write(s)
