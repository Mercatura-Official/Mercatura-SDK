/* SDK6 temporary candidate qualification only; MIT license. No secret diagnostics. */
#include <sodium.h>
#include <argon2.h>
#include <assert.h>
#include <stdlib.h>
#include <string.h>
#include <stdio.h>
static unsigned frees;
static int allocate(uint8_t** p,size_t n){*p=malloc(n);return *p?0:-1;}
static int fail_allocate(uint8_t** p,size_t n){(void)n;*p=NULL;return -1;}
static void release(uint8_t* p,size_t n){size_t i;unsigned acc=0;for(i=0;i<n;++i)acc|=p[i];assert(acc==0);++frees;free(p);}
int main(void){
    uint8_t password[32],salt[32],secret[8],ad[12],out[32],expected[32];size_t i;
    const char* hex="0d640df58d78766c08c037a34a8b53c9d01ef0452d75b65eb52520e96b01e659";
    argon2_context ctx;
    memset(password,1,sizeof password);memset(salt,2,sizeof salt);memset(secret,3,sizeof secret);memset(ad,4,sizeof ad);
    for(i=0;i<32;++i){unsigned x;assert(sscanf(hex+2*i,"%2x",&x)==1);expected[i]=(uint8_t)x;}
    memset(&ctx,0,sizeof ctx);ctx.out=out;ctx.outlen=32;ctx.pwd=password;ctx.pwdlen=32;ctx.salt=salt;ctx.saltlen=16;
    ctx.secret=secret;ctx.secretlen=8;ctx.ad=ad;ctx.adlen=12;ctx.t_cost=3;ctx.m_cost=32;ctx.lanes=4;ctx.threads=4;
    ctx.version=ARGON2_VERSION_13;ctx.allocate_cbk=allocate;ctx.free_cbk=release;ctx.flags=ARGON2_FLAG_CLEAR_PASSWORD|ARGON2_FLAG_CLEAR_SECRET;
    assert(argon2_ctx(&ctx,Argon2_id)==ARGON2_OK);assert(memcmp(out,expected,32)==0);assert(frees==1);
    for(i=0;i<32;++i)assert(password[i]==0);for(i=0;i<8;++i)assert(secret[i]==0);
    for(i=0;i<32;++i)salt[i]=(uint8_t)i;
    assert(argon2id_hash_raw(2,32,1,"disposable-test",15,salt,32,out,32)==ARGON2_OK);
    salt[31]^=1;assert(argon2id_hash_raw(2,32,1,"disposable-test",15,salt,32,expected,32)==ARGON2_OK);assert(memcmp(out,expected,32)!=0);
    ctx.allocate_cbk=fail_allocate;ctx.pwdlen=0;ctx.secretlen=0;assert(argon2_ctx(&ctx,Argon2_id)==ARGON2_MEMORY_ALLOCATION_ERROR);
    assert(sodium_init()>=0);assert(strcmp(sodium_version_string(),"1.0.22")==0);
    {
        uint8_t key[32],nonce[24],cipher[48],plain[32],message[32];unsigned long long clen=0,plen=0;
        memset(key,0x41,32);memset(nonce,0x42,24);memset(message,0x43,32);
        assert(crypto_aead_xchacha20poly1305_ietf_encrypt(cipher,&clen,message,32,ad,12,NULL,nonce,key)==0);assert(clen==48);
        assert(crypto_aead_xchacha20poly1305_ietf_decrypt(plain,&plen,NULL,cipher,clen,ad,12,nonce,key)==0);assert(plen==32 && memcmp(plain,message,32)==0);
        for(i=0;i<48;++i){cipher[i]^=1;memset(plain,0x55,32);plen=99;
            assert(crypto_aead_xchacha20poly1305_ietf_decrypt(plain,&plen,NULL,cipher,clen,ad,12,nonce,key)==-1);assert(plen==0);
            assert(memcmp(plain,message,32)!=0);cipher[i]^=1;}
        ad[0]^=1;assert(crypto_aead_xchacha20poly1305_ietf_decrypt(plain,&plen,NULL,cipher,clen,ad,12,nonce,key)==-1);ad[0]^=1;
        key[0]^=1;assert(crypto_aead_xchacha20poly1305_ietf_decrypt(plain,&plen,NULL,cipher,clen,ad,12,nonce,key)==-1);
        sodium_memzero(key,32);sodium_memzero(plain,32);
    }
    sodium_memzero(out,32);sodium_memzero(expected,32);
    puts("PASS: RFC9106 Argon2id KAT, full salt32 sensitivity, password/workspace cleanup, allocation failure, XChaCha authentication failures");
    return 0;
}
