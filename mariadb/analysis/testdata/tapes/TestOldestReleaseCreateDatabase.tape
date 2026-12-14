-- pin: mariadb107 mariadb:10.7.8 sha256:9a48ac9f196f3d4fd6fea2cab59a49df9e7ca459bf14b2f7b85a0e38a5454571 mariadb-10.7.8

== TestOldestReleaseCreateDatabase mariadb107#1
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb4`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_utf8mb4` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb4`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb4_bin`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_utf8mb4_bin` CHARACTER SET utf8mb4 COLLATE utf8mb4_bin;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb4_bin`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_unicode`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_unicode` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_520_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_unicode`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb3`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_utf8mb3` CHARACTER SET utf8mb3 COLLATE utf8mb3_general_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8mb3`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_utf8` CHARACTER SET utf8 COLLATE utf8_general_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_utf8`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_latin1`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_latin1` CHARACTER SET latin1 COLLATE latin1_swedish_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_latin1`
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_``quoted```
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_``quoted``` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_``quoted```
< ok 0 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_folded`
< ok 0 0
> exec
| CREATE DATABASE `omni_oldest_folded` CHARACTER SET utf8mb4 COLLATE utf8mb4_general_ci;
< ok 1 0
> exec
| DROP DATABASE IF EXISTS `omni_oldest_folded`
< ok 0 0
