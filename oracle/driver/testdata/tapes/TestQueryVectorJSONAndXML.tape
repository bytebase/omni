-- pin: default gvenzl/oracle-free:23.26.3-slim-faststart sha256:f5ff19033860d662c821cb04eb10483fa94f14f78eae252d054291ea07028093 23.26.3.0.0

== TestQueryVectorJSONAndXML default#1
> exec
|
| CREATE USER OMNI_APP NO AUTHENTICATION QUOTA UNLIMITED ON USERS
< ok 0 0
> exec
|
| GRANT CREATE SESSION, CREATE TABLE TO OMNI_APP
< ok 0 0
> exec
|
| CREATE TABLE OMNI_APP.V (ID NUMBER(4) PRIMARY KEY, F32 VECTOR(4, FLOAT32), F64 VECTOR(2, FLOAT64), I8 VECTOR(3, INT8), J JSON)
< ok 0 0
> exec
|
| INSERT INTO OMNI_APP.V VALUES (1, TO_VECTOR('[1.5,0,-2,0.1]', 4, FLOAT32), TO_VECTOR('[0.1,1e-300]', 2, FLOAT64), TO_VECTOR('[1,-2,127]', 3, INT8), JSON('{"a":1,"b":[true,null,"x"]}'))
< ok 1 0
> exec
|
| INSERT INTO OMNI_APP.V VALUES (2, NULL, NULL, NULL, NULL)
< ok 1 0
> exec
|
| CREATE TABLE OMNI_APP.X (ID NUMBER(4) PRIMARY KEY, X XMLTYPE)
< ok 0 0
> exec
|
| INSERT INTO OMNI_APP.X VALUES (1, XMLTYPE('<r><a>1</a></r>'))
< ok 1 0
> query
| SELECT F32, F64, I8, VECTOR_SERIALIZE(F32), VECTOR_SERIALIZE(F64), VECTOR_SERIALIZE(I8) FROM OMNI_APP.V ORDER BY ID
< result
< column "F32" "TNSType(127)"
< column "F64" "TNSType(127)"
< column "I8" "TNSType(127)"
< column "VECTOR_SERIALIZE(F32)" "NCHAR" "string"
< column "VECTOR_SERIALIZE(F64)" "NCHAR" "string"
< column "VECTOR_SERIALIZE(I8)" "NCHAR" "string"
< row
: go []float32
| [1.5, 0, -2, 0.1]
: go []float64
| [0.1, 1e-300]
: bytes
|q "\x01\xfe\x7f"
: string
| [1.5E+000,0,-2.0E+000,1.00000001E-001]
: string
| [1.0000000000000001E-001,1.0E-300]
: string
| [1,-2,127]
< row
: null
: null
: null
: null
: null
: null
> query
|
| SELECT J FROM OMNI_APP.V ORDER BY ID
< result
< column "J" "OCIBlobLocator" "[]uint8"
< row
: bytes
| {"a":1,"b":[true,null,"x"]}
< row
: null
> query
|
| SELECT X FROM OMNI_APP.X
< result
< column "X" "XMLType"
< row
: string
| <r>
|   <a>1</a>
| </r>
|
