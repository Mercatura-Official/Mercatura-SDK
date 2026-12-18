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
add_library(mercatura_static STATIC $<TARGET_OBJECTS:mercatura_objects>)
set_target_properties(mercatura_static PROPERTIES OUTPUT_NAME mercatura)
foreach(target mercatura mercatura_static)
  target_include_directories(${target} PUBLIC $<BUILD_INTERFACE:${CMAKE_CURRENT_SOURCE_DIR}/include>
    $<INSTALL_INTERFACE:${CMAKE_INSTALL_INCLUDEDIR}>)
endforeach()
target_compile_definitions(mercatura_static INTERFACE MCA_STATIC)
install(TARGETS mercatura mercatura_static LIBRARY DESTINATION ${CMAKE_INSTALL_LIBDIR}
  ARCHIVE DESTINATION ${CMAKE_INSTALL_LIBDIR} RUNTIME DESTINATION ${CMAKE_INSTALL_BINDIR})
install(DIRECTORY include/ DESTINATION ${CMAKE_INSTALL_INCLUDEDIR} FILES_MATCHING PATTERN "*.h")
install(FILES ../LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME SDK-LICENSE)
install(FILES third_party/core/COPYING DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME CORE-COPYING)
install(FILES third_party/mldsa-native/LICENSE DESTINATION ${CMAKE_INSTALL_DATADIR}/libmercatura/licenses RENAME MLDSA-LICENSE)
if(BUILD_TESTING)
  add_executable(mca_build_test tests/build.cpp)
  target_compile_features(mca_build_test PRIVATE cxx_std_20)
  target_link_libraries(mca_build_test PRIVATE mercatura_static)
  if(MCA_SANITIZERS)
    target_compile_options(mca_build_test PRIVATE -fsanitize=address,undefined -fno-omit-frame-pointer)
  endif()
  add_test(NAME native_build_contract COMMAND mca_build_test)
endif()
