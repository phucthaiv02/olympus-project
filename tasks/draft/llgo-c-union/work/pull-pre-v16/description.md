Add the directive `//llgo:union` before the definition of the type.  So, for example,  
`//llgo:union`  
`type Value struct { I int32; D float64; P *byte }` 
is equivalent to  
`union Value { int32_t i; double d; char *p; }` 
in C.  Fields may be any integer type, floating point, boolean, array, pointer, or a combination of these, or another union. 

Each field of the union gives the name of, and type for, that member. As with C, the bytes written to any field will be read out correctly if read from a different field. It is desirable that "union" have a single meaning throughout the program, no matter how many places it appears, and in particular when passed to, and returned from, functions via reflection. Any objects pointed to by a field of type pointer within a union must remain alive while the union itself lives. 

It is expected that the output of the program will match that of a corresponding C program written with clang. This includes the size of the union, the alignment and offset of each field, and data read and written via different fields. Also relevant are calls to C functions, specified via //go: linkname, which take and return unions, and structs which contain unions. Two unions are equal, for purposes of comparison with == or as keys in a map, if they have identical contents. 

Conversion between a union and a normal struct, directly or via pointers, is not required. 