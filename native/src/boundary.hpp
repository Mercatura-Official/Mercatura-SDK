// Copyright (c) 2026 The Mercatura Core developers. MIT license.
#ifndef MCA_BOUNDARY_HPP
#define MCA_BOUNDARY_HPP
#include <cstdint>
#include <new>
#include <utility>
namespace mercatura::sdk {
struct Failure { uint32_t code; };
inline void require(bool condition,uint32_t code=4001) {
    if(!condition) throw Failure{code};
}
template<class F> uint32_t boundary(F&& operation) noexcept {
    try { return std::forward<F>(operation)(); }
    catch(const Failure& failure) { return failure.code; }
    catch(const std::bad_alloc&) { return 9007; }
    catch(...) { return 9009; }
}
}
#endif
