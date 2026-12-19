# SPDX-License-Identifier: MIT
"""Core-compatible native primitives; no wallet or transaction authorization."""
import ctypes as _c
from contextlib import contextmanager
from pathlib import Path
from threading import RLock
from ..errors import (MercaturaError, ValidationError, CompatibilityError,
                      CryptographyError, ResourceError, ExecutionState, REGISTRY)

_P, _N, _U = _c.c_void_p, _c.c_size_t, _c.c_uint32
_TOKEN = object()
_SIGNATURES = {
    'random_bytes': [_P, _N], 'master_seed_generate': [_U, _P],
    'master_seed_import': [_P, _N, _U, _P], 'master_seed_export': [_P, _P, _N, _U],
    'master_seed_memory_status': [_P, _P], 'master_seed_destroy': [_P],
    'public_key_import': [_P, _N, _P], 'public_key_export': [_P, _P, _N],
    'public_key_destroy': [_P], 'secret_key_public_key': [_P, _P],
    'secret_key_export': [_P, _P, _N, _U], 'secret_key_memory_status': [_P, _P],
    'secret_key_destroy': [_P], 'mldsa65_keypair_generate': [_U, _P, _P],
    'mldsa65_keypair_from_seed': [_P, _N, _U, _P, _P],
    'mldsa65_sign': [_P, _P, _N, _P, _N, _P, _N],
    'mldsa65_verify': [_P, _P, _N, _P, _N, _P, _N],
    'sha256': [_P, _N, _P, _N], 'sha3_384': [_P, _N, _P, _N],
    'double_sha256': [_P, _N, _P, _N],
    'tagged_sha256': [_P, _N, _P, _N, _P, _N],
    'hmac_sha3_384': [_P, _N, _P, _N, _P, _N],
    'hkdf_sha3_384': [_P, _N, _P, _N, _P, _N, _P, _N, _N],
    'standard_keypair_derive': [_P, _P, _N, _U, _U, _U, _U, _P, _P],
    'mercaweave_keypair_derive': [_P, _P, _N, _U, _U, _U, _U, _P, _P],
    'mercaweave_address_nonce': [_P, _P, _N, _U, _U, _U, _U, _P, _N],
    'standard_key_commitment': [_P, _P, _N],
    'mercaweave_key_commitment': [_P, _P, _N, _P, _N, _P, _N],
    'get_domain': [_U, _P, _N, _P], 'validate_protocol_context': [_U, _P, _N],
    'pqh384': [_P, _N, _P, _N, _P, _N],
}

_WALLET_SIGNATURES = {
    'wallet_crypto_profile': [_U, _P, _P, _P],
    'wallet_key_generate': [_U, _P], 'wallet_key_memory_status': [_P, _P],
    'wallet_key_destroy': [_P],
    'wallet_key_wrap': [_P, _P, _N, _P, _N, _P, _N],
    'wallet_key_unwrap': [_P, _N, _P, _N, _P, _N, _U, _P],
    'wallet_key_seal_seed': [_P, _P, _P, _N, _P, _N],
    'wallet_key_open_seed': [_P, _P, _N, _P, _N, _U, _P],
}

_RECOVERY_SIGNATURES = {
    'portable_export': [_P, _U, _P, _N, _P, _N, _P, _N, _U],
    'portable_import': [_U, _P, _N, _P, _N, _U, _P, _P, _N],
}
_CHUNK_SIGNATURES = {
    'wallet_key_seal_chunk': [_P, _P, _N, _P, _N, _P, _N],
    'wallet_key_open_chunk': [_P, _P, _N, _P, _N, _P, _N],
}
_GROUP_SIGNATURES = {
    'mercaweave_records_mac': [_P, _P, _N, _P, _N, _P, _N],
}

def _check(code):
    if code == 0:
        return
    code = code if code in REGISTRY else 9009
    category = REGISTRY[code][1]
    cls = {'validation': ValidationError, 'compatibility': CompatibilityError,
           'cryptography': CryptographyError, 'resource_internal': ResourceError}.get(category, MercaturaError)
    raise cls(code, execution_state=ExecutionState.NOT_SUBMITTED) from None


def _integer(value, maximum=0xffffffff):
    if type(value) is not int or not 0 <= value <= maximum:
        _check(4001)
    return value


def _flag(value):
    if type(value) is not bool:
        _check(4001)
    return int(value)


def _input(data):
    # Borrow caller-owned buffers, avoiding an additional plaintext secret copy.
    # The ctypes view pins bytearrays against resizing for the duration of a call.
    if type(data) is bytes:
        return _c.c_char_p(data), len(data)
    if type(data) is bytearray:
        return (_c.c_uint8 * len(data)).from_buffer(data), len(data)
    _check(4001)


def _output(size, function, *args):
    value = _c.create_string_buffer(max(1, size))
    try:
        _check(function(*args, value, size))
        return value.raw[:size]
    finally:
        _c.memset(value, 0, _c.sizeof(value))


class NativeLibrary:
    """Load an explicitly selected trusted absolute library path, never search.

    Verify the artifact and provenance before loading: a native library can
    execute arbitrary host code. ABI checks establish compatibility only.
    """
    __slots__ = ('_library', '_functions', 'abi_version', 'version', 'capabilities')

    def __init__(self, path):
        try:
            selected = Path(path)
            if not selected.is_absolute() or not selected.is_file():
                _check(7001)
            lib = _c.CDLL(str(selected.resolve()))
        except (OSError, TypeError, ValueError):
            _check(7001)
        try:
            lib.mca_get_abi_version.argtypes = []
            lib.mca_get_abi_version.restype = _U
            self.abi_version = lib.mca_get_abi_version()
            if self.abi_version != 65536:
                _check(5007)
            lib.mca_get_library_version.argtypes = []
            lib.mca_get_library_version.restype = _c.c_char_p
            raw_version = lib.mca_get_library_version()
            if raw_version is None:
                _check(5007)
            self.version = raw_version.decode('ascii')
            lib.mca_get_capabilities.argtypes = []
            lib.mca_get_capabilities.restype = _c.c_uint64
            self.capabilities = lib.mca_get_capabilities()
            functions = {}
            for name, args in _SIGNATURES.items():
                f = getattr(lib, 'mca_' + name)
                f.argtypes = args
                f.restype = None if name.endswith('_destroy') else _U
                functions[name] = f
            if self.capabilities & 32:
                f = lib.mca_master_seed_keypair
                f.argtypes = [_P, _U, _P, _P]
                f.restype = _U
                functions['master_seed_keypair'] = f
            if self.capabilities & 64:
                for name, args in _WALLET_SIGNATURES.items():
                    f = getattr(lib, 'mca_' + name)
                    f.argtypes = args
                    f.restype = None if name.endswith('_destroy') else _U
                    functions[name] = f
            for capability, signatures in ((128, _RECOVERY_SIGNATURES), (256, _CHUNK_SIGNATURES), (512, _GROUP_SIGNATURES)):
                if self.capabilities & capability:
                    if capability == 256 and not self.capabilities & 64: _check(5007)
                    for name, args in signatures.items():
                        f = getattr(lib, 'mca_' + name); f.argtypes = args; f.restype = _U
                        functions[name] = f
        except (AttributeError, UnicodeError):
            _check(5007)
        self._library, self._functions = lib, functions

    def __repr__(self):
        return f'NativeLibrary(abi={self.abi_version}, capabilities={self.capabilities})'

    def _require(self, bit):
        if self.capabilities & bit != bit:
            _check(5004)

    def random_bytes(self, length):
        self._require(2)
        return _output(_integer(length, 1024 * 1024), self._functions['random_bytes'])

    def master_seed(self, data=None, *, require_lock=False):
        self._require(1 | (2 if data is None else 0))
        result = MasterSeed(self, _TOKEN)
        try:
            flags = _flag(require_lock)
            if data is None:
                code = self._functions['master_seed_generate'](flags, _c.byref(result._ptr))
            else:
                pointer, length = _input(data)
                code = self._functions['master_seed_import'](pointer, length, flags, _c.byref(result._ptr))
            _check(code)
            return result
        except BaseException:
            result.close()
            raise

    def import_portable(self, record, genesis, *, format, require_lock=False):
        self._require(128)
        if type(format) is not int or format not in (1, 2): _check(4001)
        r, rl = _input(record); g, gl = _input(genesis)
        result = MasterSeed(self, _TOKEN); metadata = _c.create_string_buffer(12)
        try:
            _check(self._functions['portable_import'](format, g, gl, r, rl, _flag(require_lock), _c.byref(result._ptr), metadata, 12))
            return result, tuple(int.from_bytes(metadata.raw[i:i+4], 'little') for i in (0,4,8))
        except BaseException:
            result.close(); raise

    def wallet_crypto_profile(self):
        self._require(64)
        memory, passes, lanes = _U(), _U(), _U()
        _check(self._functions['wallet_crypto_profile'](1, _c.byref(memory), _c.byref(passes), _c.byref(lanes)))
        return {'profile': 1, 'memory_kib': memory.value, 'passes': passes.value, 'lanes': lanes.value, 'salt_bytes': 32}

    def wallet_key(self, *, require_lock=False):
        self._require(64)
        result = WalletKey(self, _TOKEN)
        try:
            _check(self._functions['wallet_key_generate'](_flag(require_lock), _c.byref(result._ptr)))
            return result
        except BaseException:
            result.close()
            raise

    def unwrap_wallet_key(self, password, context, envelope, *, require_lock=False):
        self._require(64)
        p, pl = _input(password)
        c, cl = _input(context)
        e, el = _input(envelope)
        result = WalletKey(self, _TOKEN)
        try:
            _check(self._functions['wallet_key_unwrap'](p, pl, c, cl, e, el, _flag(require_lock), _c.byref(result._ptr)))
            return result
        except BaseException:
            result.close()
            raise

    def public_key(self, data):
        self._require(1)
        result = PublicKey(self, _TOKEN)
        try:
            pointer, length = _input(data)
            _check(self._functions['public_key_import'](pointer, length, _c.byref(result._ptr)))
            return result
        except BaseException:
            result.close()
            raise

    def _pair(self, name, *args):
        self._require(4)
        secret, public = SecretKey(self, _TOKEN), PublicKey(self, _TOKEN)
        try:
            _check(self._functions[name](*args, _c.byref(secret._ptr), _c.byref(public._ptr)))
            return secret, public
        except BaseException:
            secret.close()
            public.close()
            raise

    def keypair(self, seed=None, *, require_lock=False):
        flags = _flag(require_lock)
        if seed is None:
            self._require(2)
            return self._pair('mldsa65_keypair_generate', flags)
        pointer, length = _input(seed)
        return self._pair('mldsa65_keypair_from_seed', pointer, length, flags)

    def _hash(self, name, data, size):
        self._require(8)
        pointer, length = _input(data)
        return _output(size, self._functions[name], pointer, length)

    def sha256(self, data): return self._hash('sha256', data, 32)
    def sha3_384(self, data): return self._hash('sha3_384', data, 48)
    def double_sha256(self, data): return self._hash('double_sha256', data, 32)

    def _two_hash(self, name, first, data, size):
        self._require(16 if name == 'pqh384' else 8)
        a, al = _input(first)
        b, bl = _input(data)
        return _output(size, self._functions[name], a, al, b, bl)

    def tagged_sha256(self, tag, data): return self._two_hash('tagged_sha256', tag, data, 32)
    def hmac_sha3_384(self, key, data): return self._two_hash('hmac_sha3_384', key, data, 48)
    def pqh384(self, tag, data): return self._two_hash('pqh384', tag, data, 48)

    def hkdf_sha3_384(self, ikm, salt, info, length):
        self._require(8)
        _integer(length, 12240)
        a, al = _input(ikm)
        b, bl = _input(salt)
        d, dl = _input(info)
        output = _c.create_string_buffer(max(1, length))
        try:
            _check(self._functions['hkdf_sha3_384'](a, al, b, bl, d, dl, output, length, length))
            return output.raw[:length]
        finally:
            _c.memset(output, 0, _c.sizeof(output))

    def domain(self, identifier):
        self._require(16)
        value = _c.create_string_buffer(255)
        written = _N()
        _check(self._functions['get_domain'](_integer(identifier), value, 255, _c.byref(written)))
        return value.raw[:written.value]

    def validate_protocol_context(self, identifier, context):
        self._require(16)
        data, length = _input(context)
        _check(self._functions['validate_protocol_context'](_integer(identifier), data, length))


class _Handle:
    __slots__ = ('_owner', '_ptr', '_lock')
    _kind = ''

    def __init__(self, owner, token=None):
        if token is not _TOKEN:
            _check(4001)
        self._lock = RLock()
        self._owner = owner
        self._ptr = _P()

    @contextmanager
    def _use(self):
        with self._lock:
            if not self._ptr.value:
                _check(4001)
            yield self._ptr

    def close(self):
        with self._lock:
            if self._ptr.value:
                self._owner._functions[self._kind + '_destroy'](self._ptr)
                self._ptr = _P()

    def __enter__(self):
        with self._use():
            return self

    def __exit__(self, *unused):
        self.close()

    def __del__(self):
        try:
            self.close()
        except BaseException:
            pass

    def __repr__(self):
        return type(self).__name__ + '(opaque)'

    def __reduce_ex__(self, protocol):
        raise TypeError('Native handles cannot be serialized')

    @property
    def memory_locked(self):
        with self._use() as pointer:
            value = _U()
            _check(self._owner._functions[self._kind + '_memory_status'](pointer, _c.byref(value)))
            return bool(value.value & 1)

    def export_secret(self, *, consent=False):
        if consent is not True:
            _check(4001)
        size = 32 if self._kind == 'master_seed' else 4032
        output = _c.create_string_buffer(size)
        try:
            with self._use() as pointer:
                _check(self._owner._functions[self._kind + '_export'](pointer, output, size, 1))
            return output.raw
        finally:
            _c.memset(output, 0, size)


class WalletKey(_Handle):
    """Opaque data-encryption key: seal native seed handles, never export key bytes."""
    __slots__ = ()
    _kind = 'wallet_key'

    def export_secret(self, *, consent=False):
        _check(4001)

    def wrap(self, password, context):
        p, pl = _input(password)
        c, cl = _input(context)
        with self._use() as pointer:
            return _output(124, self._owner._functions['wallet_key_wrap'], pointer, p, pl, c, cl)

    def seal_seed(self, seed, context):
        if type(seed) is not MasterSeed or seed._owner is not self._owner:
            _check(4001)
        c, cl = _input(context)
        with self._use() as pointer, seed._use() as master:
            return _output(88, self._owner._functions['wallet_key_seal_seed'], pointer, master, c, cl)

    def seal_chunk(self, plaintext, context):
        self._owner._require(256)
        c, cl = _input(context); data, length = _input(plaintext)
        if length > 1048576: _check(4001)
        with self._use() as pointer:
            return _output(length + 56, self._owner._functions['wallet_key_seal_chunk'], pointer, c, cl, data, length)

    def open_chunk(self, envelope, context):
        self._owner._require(256)
        c, cl = _input(context); data, length = _input(envelope)
        if not 56 <= length <= 1048576 + 56: _check(4001)
        with self._use() as pointer:
            return _output(length - 56, self._owner._functions['wallet_key_open_chunk'], pointer, c, cl, data, length)

    def open_seed(self, context, envelope, *, require_lock=False):
        c, cl = _input(context)
        e, el = _input(envelope)
        result = MasterSeed(self._owner, _TOKEN)
        try:
            with self._use() as pointer:
                _check(self._owner._functions['wallet_key_open_seed'](pointer, c, cl, e, el, _flag(require_lock), _c.byref(result._ptr)))
            return result
        except BaseException:
            result.close()
            raise


class MasterSeed(_Handle):
    __slots__ = ()
    _kind = 'master_seed'

    def group_records_mac(self, genesis: bytes, metadata: bytes) -> bytes:
        """Core record MAC only; does not establish ownership or freshness."""
        self._owner._require(512)
        g, gl = _input(genesis); data, length = _input(metadata)
        with self._use() as pointer:
            return _output(48, self._owner._functions['mercaweave_records_mac'], pointer, g, gl, data, length)

    def export_portable(self, genesis, *, format, metadata=(), consent=False):
        self._owner._require(128)
        if consent is not True or type(format) is not int or format not in (1, 2) or type(metadata) is not tuple or len(metadata) != (3 if format == 1 else 0): _check(4001)
        encoded = b''.join(_integer(value).to_bytes(4, 'little') for value in metadata)
        g, gl = _input(genesis); m, ml = _input(encoded); size = 144 if format == 1 else 160
        output = _c.create_string_buffer(size)
        try:
            with self._use() as pointer:
                _check(self._owner._functions['portable_export'](pointer, format, g, gl, m, ml, output, size, 1))
            return output.raw
        finally:
            _c.memset(output, 0, size)

    def keypair(self, *, require_lock=False):
        self._owner._require(32 | 4)
        flags = _flag(require_lock)
        with self._use() as pointer:
            return self._owner._pair('master_seed_keypair', pointer, flags)

    def _derive(self, group, genesis, account, purpose, index, require_lock):
        self._owner._require(16 | 4)
        data, length = _input(genesis)
        a, p, i, flags = _integer(account), _integer(purpose), _integer(index), _flag(require_lock)
        with self._use() as pointer:
            return self._owner._pair('mercaweave_keypair_derive' if group else 'standard_keypair_derive', pointer, data, length, a, p, i, flags)

    def derive_standard(self, genesis, account, branch, index, *, require_lock=False):
        return self._derive(False, genesis, account, branch, index, require_lock)

    def derive_mercaweave(self, genesis, account, purpose, group, *, require_lock=False):
        return self._derive(True, genesis, account, purpose, group, require_lock)

    def address_nonce(self, genesis, account, purpose, group, address_index):
        self._owner._require(16)
        data, length = _input(genesis)
        a, p, g, i = map(_integer, (account, purpose, group, address_index))
        with self._use() as pointer:
            return _output(32, self._owner._functions['mercaweave_address_nonce'], pointer, data, length, a, p, g, i)


class SecretKey(_Handle):
    __slots__ = ()
    _kind = 'secret_key'

    def public_key(self):
        result = PublicKey(self._owner, _TOKEN)
        try:
            with self._use() as pointer:
                _check(self._owner._functions['secret_key_public_key'](pointer, _c.byref(result._ptr)))
            return result
        except BaseException:
            result.close()
            raise

    def sign(self, message, *, context=b''):
        self._owner._require(4 | 2)
        a, al = _input(message)
        b, bl = _input(context)
        with self._use() as pointer:
            return _output(3309, self._owner._functions['mldsa65_sign'], pointer, a, al, b, bl)


class PublicKey(_Handle):
    __slots__ = ()
    _kind = 'public_key'

    @property
    def memory_locked(self):
        raise AttributeError('Public keys do not contain locked secret storage')

    def export_secret(self, *, consent=False):
        _check(4001)

    def export(self):
        with self._use() as pointer:
            return _output(1952, self._owner._functions['public_key_export'], pointer)

    def verify(self, message, signature, *, context=b''):
        self._owner._require(4)
        a, al = _input(message)
        b, bl = _input(context)
        d, dl = _input(signature)
        with self._use() as pointer:
            code = self._owner._functions['mldsa65_verify'](pointer, a, al, b, bl, d, dl)
        if code == 7007:
            return False
        _check(code)
        return True

    def standard_commitment(self):
        self._owner._require(16)
        with self._use() as pointer:
            return _output(32, self._owner._functions['standard_key_commitment'], pointer)

    def mercaweave_commitment(self, genesis, nonce):
        self._owner._require(16)
        a, al = _input(genesis)
        b, bl = _input(nonce)
        with self._use() as pointer:
            return _output(32, self._owner._functions['mercaweave_key_commitment'], pointer, a, al, b, bl)
