cmake_minimum_required(VERSION 3.22)
project(libmercatura VERSION 1.0.0 LANGUAGES C CXX)
include(GNUInstallDirs)
include(CTest)
set(CMAKE_C_STANDARD 99)
set(CMAKE_C_STANDARD_REQUIRED ON)
set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)
set(CMAKE_CXX_EXTENSIONS OFF)
set(CMAKE_EXPORT_COMPILE_COMMANDS ON)
option(MCA_WARNINGS_AS_ERRORS "Treat compiler warnings as errors" OFF)
option(MCA_SANITIZERS "Enable address and undefined-behavior sanitizers" OFF)
if(NOT CMAKE_BUILD_TYPE AND NOT CMAKE_CONFIGURATION_TYPES)
  set(CMAKE_BUILD_TYPE Debug CACHE STRING "Debug or Release" FORCE)
endif()
add_library(mercatura_objects OBJECT
  src/version.cpp
  src/abi.cpp
  src/domains.cpp
  src/hashes.cpp
  src/mldsa.cpp
  src/random.cpp
  src/memory.cpp
  src/memory_api.cpp
  third_party/core/crypto/sha256.cpp
  third_party/core/crypto/sha3.cpp
  third_party/core/crypto/hmac_sha3_384.cpp
  third_party/core/crypto/hkdf_sha3_384.cpp
  third_party/core/support/cleanse.cpp
  third_party/core/crypto/mercatura_mldsa.c
  third_party/mldsa-native/mldsa/mldsa_native.c)
set_target_properties(mercatura_objects PROPERTIES POSITION_INDEPENDENT_CODE ON
  C_VISIBILITY_PRESET hidden CXX_VISIBILITY_PRESET hidden VISIBILITY_INLINES_HIDDEN ON)
target_include_directories(mercatura_objects PUBLIC include PRIVATE
  third_party/core third_party/mldsa-native/mldsa src)
target_compile_definitions(mercatura_objects PRIVATE DISABLE_OPTIMIZED_SHA256
  MLD_CONFIG_PARAMETER_SET=65 MLD_CONFIG_CORE_API_ONLY MCA_BUILDING_LIBRARY)
# Core's disabled autodetection parameter is intentionally unused in portable mode.
# Keep the copied source unchanged and scope this warning exception to that file.
if(MSVC)
  set_source_files_properties(third_party/core/crypto/sha256.cpp PROPERTIES COMPILE_OPTIONS /wd4100)
else()
  set_source_files_properties(third_party/core/crypto/sha256.cpp PROPERTIES COMPILE_OPTIONS -Wno-unused-parameter)
endif()
if(MSVC)
  target_compile_options(mercatura_objects PRIVATE /W4 /UNDEBUG)
  if(MCA_WARNINGS_AS_ERRORS)
    target_compile_options(mercatura_objects PRIVATE /WX)
  endif()
else()
  target_compile_options(mercatura_objects PRIVATE -Wall -Wextra -Wpedantic -UNDEBUG)
  if(MCA_WARNINGS_AS_ERRORS)
    target_compile_options(mercatura_objects PRIVATE -Werror)
  endif()
endif()
if(MCA_SANITIZERS)
  if(MSVC)
    message(FATAL_ERROR "This sanitizer configuration is qualified only with GCC/Clang")
  endif()
  target_compile_options(mercatura_objects PRIVATE -fsanitize=address,undefined -fno-omit-frame-pointer)
  add_link_options(-fsanitize=address,undefined)
endif()
add_library(mercatura SHARED $<TARGET_OBJECTS:mercatura_objects>)
set_target_properties(mercatura PROPERTIES VERSION 1.0.0 SOVERSION 1)
if(UNIX AND NOT APPLE)
  target_link_options(mercatura PRIVATE "LINKER:--version-script=${CMAKE_CURRENT_SOURCE_DIR}/mercatura.map" "LINKER:--no-undefined")
  set_property(TARGET mercatura APPEND PROPERTY LINK_DEPENDS "${CMAKE_CURRENT_SOURCE_DIR}/mercatura.map")
endif()
add_library(mercatura_static STATIC $<TARGET_OBJECTS:mercatura_objects>)
set_target_properties(mercatura_static PROPERTIES OUTPUT_NAME mercatura)
foreach(target mercatura mercatura_static)
  target_include_directories(${target} PUBLIC $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>)
endforeach()
target_compile_definitions(mercatura_static INTERFACE MCA_STATIC)
if(WIN32)
  target_link_libraries(mercatura PRIVATE bcrypt)
  target_link_libraries(mercatura_static PUBLIC bcrypt)
elseif(APPLE)
  target_link_libraries(mercatura PRIVATE "-framework Security")
  target_link_libraries(mercatura_static PUBLIC "-framework Security")
endif()
install(TARGETS mercatura mercatura_static LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR} RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR} FILES_MATCHING PATTERN "*.h")
install(FILES ../LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME SDK-LICENSE)
install(FILES third_party/core/COPYING DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME CORE-COPYING)
install(FILES third_party/mldsa-native/LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME MLDSA-LICENSE)
if(BUILD_TESTING)
  # Assertions form the test oracle and must run in Release too.
  if(MSVC)
    add_compile_options(/UNDEBUG)
  else()
    add_compile_options(-UNDEBUG)
  endif()
  add_executable(mca_build_test tests/build.cpp)
  target_compile_features(mca_build_test PRIVATE cxx_std_20)
  target_link_libraries(mca_build_test PRIVATE mercatura_static)
  if(MCA_SANITIZERS)
    target_compile_options(mca_build_test PRIVATE -fsanitize=address,undefined -fno-omit-frame-pointer)
  endif()
  add_test(NAME native_build_contract COMMAND mca_build_test)
  add_executable(mca_c_consumer tests/consumer.c)
  target_link_libraries(mca_c_consumer PRIVATE mercatura)
  add_test(NAME public_c_consumer COMMAND mca_c_consumer)
  add_executable(mca_cpp_consumer tests/consumer.cpp)
  target_compile_features(mca_cpp_consumer PRIVATE cxx_std_20)
  target_link_libraries(mca_cpp_consumer PRIVATE mercatura)
  add_test(NAME public_cpp_consumer COMMAND mca_cpp_consumer)
  add_executable(mca_boundary_test tests/boundary.cpp)
  target_compile_features(mca_boundary_test PRIVATE cxx_std_20)
  target_include_directories(mca_boundary_test PRIVATE src)
  add_test(NAME native_exception_translation COMMAND mca_boundary_test)
  if(CMAKE_SYSTEM_NAME STREQUAL "Linux")
    find_package(Threads REQUIRED)
    add_executable(mca_memory_test tests/memory.cpp)
    target_compile_features(mca_memory_test PRIVATE cxx_std_20)
    target_include_directories(mca_memory_test PRIVATE src third_party/core)
    target_link_libraries(mca_memory_test PRIVATE mercatura_static Threads::Threads)
    target_link_options(mca_memory_test PRIVATE "LINKER:--wrap=mmap" "LINKER:--wrap=mlock" "LINKER:--wrap=munmap")
    add_test(NAME native_secure_memory COMMAND mca_memory_test)
    add_executable(mca_random_test tests/random.cpp)
    target_link_libraries(mca_random_test PRIVATE mercatura_static)
    target_link_options(mca_random_test PRIVATE "LINKER:--wrap=getrandom")
    add_test(NAME native_os_randomness COMMAND mca_random_test)
    add_executable(mca_mldsa_test tests/mldsa.cpp)
    target_include_directories(mca_mldsa_test PRIVATE third_party/core)
    target_link_libraries(mca_mldsa_test PRIVATE mercatura_static)
    target_link_options(mca_mldsa_test PRIVATE "LINKER:--wrap=getrandom")
    add_test(NAME native_mldsa65 COMMAND mca_mldsa_test)
  endif()
  if(UNIX AND NOT APPLE)
    find_package(Python3 REQUIRED COMPONENTS Interpreter)
    add_test(NAME native_domains COMMAND ${Python3_EXECUTABLE} "${CMAKE_CURRENT_SOURCE_DIR}/tests/domains.py" $<TARGET_FILE:mercatura>)
    add_test(NAME native_hash_kdf COMMAND ${Python3_EXECUTABLE} "${CMAKE_CURRENT_SOURCE_DIR}/tests/hashes.py" $<TARGET_FILE:mercatura>)
    add_test(NAME native_public_symbol_inventory COMMAND ${Python3_EXECUTABLE}
      "${CMAKE_CURRENT_SOURCE_DIR}/tests/symbols.py" $<TARGET_FILE:mercatura>)
  endif()
endif()

# Optional local qualification oracle: compile pinned Core sources in SDK build
# directories only. Never part of installation or a runtime dependency.
set(MCA_CORE_REFERENCE "" CACHE PATH "Unmodified pinned Core checkout for parity tests")
if(BUILD_TESTING AND MCA_CORE_REFERENCE AND CMAKE_SYSTEM_NAME STREQUAL "Linux")
  set(core "${MCA_CORE_REFERENCE}/src")
  add_executable(mca_core_parity tests/core_parity.cpp
    ${core}/crypto/sha256.cpp ${core}/crypto/sha3.cpp
    ${core}/crypto/hmac_sha3_384.cpp ${core}/crypto/hkdf_sha3_384.cpp
    ${core}/crypto/mercatura_pqderive.cpp ${core}/crypto/mercatura_pqhash.cpp
    ${core}/crypto/mercatura_mldsa.c ${core}/crypto/mldsa_native/mldsa/mldsa_native.c
    ${core}/script/pqgroup.cpp ${core}/support/cleanse.cpp)
  target_include_directories(mca_core_parity PRIVATE ${core} ${core}/crypto/mldsa_native/mldsa)
  target_compile_definitions(mca_core_parity PRIVATE DISABLE_OPTIMIZED_SHA256 MLD_CONFIG_PARAMETER_SET=65 MLD_CONFIG_CORE_API_ONLY)
  target_compile_options(mca_core_parity PRIVATE -ffunction-sections -fdata-sections)
  target_link_options(mca_core_parity PRIVATE "LINKER:--gc-sections")
  target_link_libraries(mca_core_parity PRIVATE mercatura)
  add_test(NAME native_pinned_core_parity COMMAND mca_core_parity)
endif()
