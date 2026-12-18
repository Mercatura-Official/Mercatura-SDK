# SDK6 qualified Linux portable C profile; no downloads or host crypto dependency.
# Reference sources stay unchanged. Scoped compiler macros privatize symbols.
if(NOT CMAKE_SYSTEM_NAME STREQUAL "Linux")
  message(FATAL_ERROR "Wallet dependency profile is qualified for Linux only; disable MCA_WALLET_CRYPTO for legacy native functionality")
endif()
find_package(Threads REQUIRED)
add_library(mca_wallet_argon2 OBJECT
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/argon2.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/core.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/blake2/blake2b.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/thread.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/encoding.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-argon2/src/ref.c"
)
target_include_directories(mca_wallet_argon2 PRIVATE third_party/wallet-argon2/include third_party/wallet-argon2/src)
target_compile_options(mca_wallet_argon2 PRIVATE -include "${CMAKE_CURRENT_SOURCE_DIR}/config/wallet_argon2_namespace.h")
add_library(mca_wallet_sodium OBJECT
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_aead/aegis128l/aead_aegis128l.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_aead/aegis256/aead_aegis256.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_aead/xchacha20poly1305/aead_xchacha20poly1305.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_aead/aegis128l/aegis128l_soft.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_aead/aegis256/aegis256_soft.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_pwhash/argon2/argon2-core.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_pwhash/argon2/argon2-fill-block-ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_generichash/blake2b/ref/blake2b-compress-ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_pwhash/argon2/blake2b-long.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_generichash/blake2b/ref/blake2b-ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_stream/chacha20/ref/chacha20_ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/sodium/core.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_core/hchacha20/core_hchacha20.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_core/salsa/ref/core_salsa_ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_core/ed25519/ref10/ed25519_ref10.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_generichash/blake2b/ref/generichash_blake2b.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_onetimeauth/poly1305/onetimeauth_poly1305.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_onetimeauth/poly1305/donna/poly1305_donna.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/randombytes/randombytes.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/randombytes/sysrandom/randombytes_sysrandom.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/sodium/runtime.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_stream/salsa20/ref/salsa20_ref.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_scalarmult/curve25519/scalarmult_curve25519.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_core/softaes/softaes.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_stream/chacha20/stream_chacha20.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_stream/salsa20/stream_salsa20.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/sodium/utils.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_verify/verify.c"
  "${CMAKE_CURRENT_SOURCE_DIR}/third_party/wallet-sodium/src/libsodium/crypto_scalarmult/curve25519/ref10/x25519_ref10.c"
)
target_include_directories(mca_wallet_sodium PRIVATE third_party/wallet-sodium/src/libsodium/include third_party/wallet-sodium/src/libsodium/include/sodium)
target_compile_options(mca_wallet_sodium PRIVATE -fno-strict-aliasing -include "${CMAKE_CURRENT_SOURCE_DIR}/config/wallet_sodium_namespace.h")
target_compile_definitions(mca_wallet_sodium PRIVATE
  "HAVE_STDIO_H=1"
  "HAVE_STDLIB_H=1"
  "HAVE_STRING_H=1"
  "HAVE_INTTYPES_H=1"
  "HAVE_STDINT_H=1"
  "HAVE_STRINGS_H=1"
  "HAVE_SYS_STAT_H=1"
  "HAVE_SYS_TYPES_H=1"
  "HAVE_UNISTD_H=1"
  "HAVE_WCHAR_H=1"
  "STDC_HEADERS=1"
  "_ALL_SOURCE=1"
  "_COSMO_SOURCE=1"
  "_DARWIN_C_SOURCE=1"
  "_GNU_SOURCE=1"
  "_HPUX_ALT_XOPEN_SOCKET_API=1"
  "_NETBSD_SOURCE=1"
  "_OPENBSD_SOURCE=1"
  "_POSIX_PTHREAD_SEMANTICS=1"
  "__STDC_WANT_IEC_60559_ATTRIBS_EXT__=1"
  "__STDC_WANT_IEC_60559_BFP_EXT__=1"
  "__STDC_WANT_IEC_60559_DFP_EXT__=1"
  "__STDC_WANT_IEC_60559_EXT__=1"
  "__STDC_WANT_IEC_60559_FUNCS_EXT__=1"
  "__STDC_WANT_IEC_60559_TYPES_EXT__=1"
  "__STDC_WANT_LIB_EXT2__=1"
  "__STDC_WANT_MATH_SPEC_FUNCS__=1"
  "_TANDEM_SOURCE=1"
  "__EXTENSIONS__=1"
  "MINIMAL=1"
  "HAVE_PTHREAD_PRIO_INHERIT=1"
  "HAVE_PTHREAD=1"
  "HAVE_C_VARARRAYS=1"
  "HAVE_CATCHABLE_ABRT=1"
  "TLS=_Thread_local"
  "HAVE_DLFCN_H=1"
  "HAVE_SYS_MMAN_H=1"
  "HAVE_SYS_PARAM_H=1"
  "HAVE_SYS_RANDOM_H=1"
  "HAVE_SYS_AUXV_H=1"
  "HAVE_THREADS_H=1"
  "NATIVE_LITTLE_ENDIAN=1"
  "HAVE_INLINE_ASM=1"
  "HAVE_TI_MODE=1"
  "HAVE_WEAK_SYMBOLS=1"
  "HAVE_ATOMIC_OPS=1"
  "HAVE_C11_MEMORY_FENCES=1"
  "HAVE_GCC_MEMORY_FENCES=1"
  "HAVE_ALLOCA_H=1"
  "HAVE_ALLOCA=1"
  "HAVE_MMAP=1"
  "HAVE_MLOCK=1"
  "HAVE_MADVISE=1"
  "HAVE_MPROTECT=1"
  "HAVE_RAISE=1"
  "HAVE_SYSCONF=1"
  "HAVE_GETRANDOM=1"
  "HAVE_GETENTROPY=1"
  "HAVE_GETPID=1"
  "HAVE_GETAUXVAL=1"
  "HAVE_POSIX_MEMALIGN=1"
  "HAVE_NANOSLEEP=1"
  "HAVE_CLOCK_GETTIME=1"
  "HAVE_EXPLICIT_BZERO=1"
  "CONFIGURED=1"
)
foreach(target mca_wallet_argon2 mca_wallet_sodium)
  set_target_properties(${target} PROPERTIES POSITION_INDEPENDENT_CODE ON C_VISIBILITY_PRESET hidden)
  target_link_libraries(${target} PRIVATE Threads::Threads)
  if(MCA_SANITIZERS)
    target_compile_options(${target} PRIVATE -fsanitize=address,undefined -fno-omit-frame-pointer)
  endif()
endforeach()
target_sources(mercatura_objects PRIVATE src/wallet_crypto.cpp)
set(MCA_WALLET_DEPENDENCY_OBJECTS $<TARGET_OBJECTS:mca_wallet_argon2> $<TARGET_OBJECTS:mca_wallet_sodium>)
target_include_directories(mercatura_objects PRIVATE third_party/wallet-argon2/include third_party/wallet-sodium/src/libsodium/include)
set_source_files_properties(src/wallet_crypto.cpp PROPERTIES COMPILE_OPTIONS "-include;${CMAKE_CURRENT_SOURCE_DIR}/config/wallet_dependency_api.h")
target_compile_definitions(mercatura_objects PRIVATE MCA_WALLET_CRYPTO_ENABLED=1)
