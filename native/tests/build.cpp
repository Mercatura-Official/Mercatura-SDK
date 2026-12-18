// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#include <mercatura/mercatura.h>
#include <cstring>
namespace mercatura::sdk { const char* development_version() noexcept; }
int main() {
  static_assert(sizeof(uint32_t)==4 && sizeof(uint64_t)==8);
  static_assert(MCA_ABI_MAJOR==1 && MCA_MLDSA65_SIGNATURE_BYTES==3309);
  return std::strcmp(mercatura::sdk::development_version(),"1.0.0-dev");
}
