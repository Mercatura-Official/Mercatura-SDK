# Native C API

The shared SDK implementation has public C ABI version `65536` (1.0). Match the library and [public header](../../native/include/mercatura/mercatura.h) from one verified build. Before using a function family, check `mca_get_abi_version()` and the required flags from `mca_get_capabilities()`.

| Profile | Library | Capability mask |
| --- | --- | --- |
| Linux x86-64 | `libmercatura.so.1`, with a static archive available | 1023 |
| Limited Windows x64 | `libmercatura.dll`, with the applicable MinGW import library | 703 |

The Windows build omits the encrypted wallet and authenticated backup-chunk extensions. The tested C DLL is independent of the Go binding. Consult the [platform scope](compatibility.md) before selecting a feature.

Use the [disposable C consumer](../../native/examples/consumer.c) after installing the Linux profile to a trusted prefix:

```sh
gcc -std=c99 -I"$MCA_NATIVE_PREFIX/include" native/examples/consumer.c \
  -L"$MCA_NATIVE_PREFIX/lib" -lmercatura -o build/mercatura-native-example
LD_LIBRARY_PATH="$MCA_NATIVE_PREFIX/lib" build/mercatura-native-example
```

Native calls return a stable status and use explicit output buffers. Each create/import call yields an opaque handle owned by its library. Use the matching destroy function exactly once and coordinate destruction with concurrent work. Gate any secret export on explicit consent. Release application resources promptly and avoid logging secret data.

[Full C API and ownership](../native/C_API.md) · [Qualified native builds](../native/BUILD_INSTALLATION.md) · [Key management](../native/KEY_MANAGEMENT.md)

[Developer index](README.md) · [Installation](installation.md) · [Deployment security](security.md)
