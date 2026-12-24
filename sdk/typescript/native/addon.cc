// SPDX-License-Identifier: MIT
// Node-API 8 glue only. Cryptography remains in the unchanged libmercatura C ABI.
#define NAPI_VERSION 8
#include <node_api.h>
#include <mercatura/mercatura.h>
#include <dlfcn.h>
#include <algorithm>
#include <atomic>
#include <cmath>
#include <cstdint>
#include <deque>
#include <memory>
#include <set>
#include <string>
#include <vector>
#include <utility>

namespace {
constexpr size_t MAX_BYTES=16*1024*1024, MAX_PENDING_BYTES=32*1024*1024, MAX_JOBS=256, MAX_ACTIVE=4;
struct Bad {uint32_t code;};
void check(napi_status s) {if(s!=napi_ok)throw Bad{9009};}
void wipe(std::vector<uint8_t>& b) noexcept {volatile uint8_t* p=b.data();for(size_t i=0;i<b.size();++i)p[i]=0;}
struct Bytes:std::vector<uint8_t> {using std::vector<uint8_t>::vector;Bytes()=default;Bytes(Bytes&&)=default;Bytes& operator=(Bytes&&)=default;~Bytes(){wipe(*this);}};
// Exact signatures are taken from the installed, qualified public header.
#define FUNCTIONS(X) \
X(get_abi_version) X(get_library_version) X(get_capabilities) X(random_bytes) \
X(master_seed_generate) X(master_seed_import) X(master_seed_export) X(master_seed_memory_status) X(master_seed_destroy) \
X(public_key_import) X(public_key_export) X(public_key_destroy) X(secret_key_public_key) X(secret_key_export) X(secret_key_memory_status) X(secret_key_destroy) \
X(wallet_crypto_profile) X(wallet_key_generate) X(wallet_key_memory_status) X(wallet_key_destroy) X(wallet_key_wrap) X(wallet_key_unwrap) X(wallet_key_seal_seed) X(wallet_key_open_seed) \
X(portable_export) X(portable_import) X(wallet_key_seal_chunk) X(wallet_key_open_chunk) X(master_seed_keypair) X(mldsa65_keypair_generate) X(mldsa65_keypair_from_seed) X(mldsa65_sign) X(mldsa65_verify) \
X(sha256) X(sha3_384) X(double_sha256) X(tagged_sha256) X(hmac_sha3_384) X(hkdf_sha3_384) X(standard_keypair_derive) X(mercaweave_keypair_derive) X(mercaweave_address_nonce) X(standard_key_commitment) X(mercaweave_key_commitment) X(mercaweave_records_mac) X(get_domain) X(validate_protocol_context) X(pqh384)
struct Library {
 void* dl=nullptr;
 #define DECL(n) decltype(&mca_##n) n=nullptr;
 FUNCTIONS(DECL)
 #undef DECL
 static bool required(const std::string& n,uint64_t caps){
  if(n=="master_seed_keypair")return caps&32;
  if(n=="portable_export"||n=="portable_import")return caps&128;
  if(n=="wallet_key_seal_chunk"||n=="wallet_key_open_chunk")return caps&256;
  if(n=="mercaweave_records_mac")return caps&512;
  if(n.rfind("wallet_",0)==0)return caps&64;
  return true;
 }
 explicit Library(const std::string& path){
  dl=dlopen(path.c_str(),RTLD_NOW|RTLD_LOCAL);if(!dl)throw Bad{7001};
  try {
   #define LOAD(n) n=reinterpret_cast<decltype(n)>(dlsym(dl,"mca_" #n));
   FUNCTIONS(LOAD)
   #undef LOAD
   if(!get_abi_version||!get_library_version||!get_capabilities)throw Bad{5007};
   if(get_abi_version()!=MCA_ABI_VERSION)throw Bad{5007};
   const uint64_t caps=get_capabilities();if((caps&256)&&!(caps&64))throw Bad{5007};
   #define REQUIRE(n) if(!n&&required(#n,caps))throw Bad{5007};
   FUNCTIONS(REQUIRE)
   #undef REQUIRE
   const char* v = get_library_version();
   if (!v) throw Bad{5007};
   // Reviewed SDK5 and SDK6 libraries report the original version and fewer capabilities.
   const std::string version(v);
   if (version != "1.0.1" && version != "1.0.0" && version != "1.0.0-dev") throw Bad{5007};
  }catch(...){dlclose(dl);dl=nullptr;throw;}
 }
 ~Library(){if(dl)dlclose(dl);}
};
enum class Kind {Library,Seed,Secret,Public,Wallet};
struct State;
std::atomic<size_t> globalResources{0},globalEnvironments{0};
struct Resource {
 std::shared_ptr<Library> lib;Kind kind;void* ptr=nullptr;std::shared_ptr<State> state;
 Resource(std::shared_ptr<Library> l,Kind k,std::shared_ptr<State> s):lib(std::move(l)),kind(k),state(std::move(s)){}
 void destroy() noexcept;
 ~Resource();
};
struct Box {std::shared_ptr<Resource> resource;};
struct Job;
struct Ticket{Job* job=nullptr;};
struct State {
 napi_env env;bool closing=false;size_t active=0,bytes=0;std::atomic<size_t> resources{0};
 std::deque<Job*> pending;std::set<Job*> jobs;napi_async_cleanup_hook_handle cleanup=nullptr;
 explicit State(napi_env e):env(e){++globalEnvironments;}
 ~State(){--globalEnvironments;}
};
void Resource::destroy() noexcept{
 if(ptr){switch(kind){case Kind::Seed:lib->master_seed_destroy(static_cast<mca_master_seed_t*>(ptr));break;case Kind::Secret:lib->secret_key_destroy(static_cast<mca_secret_key_t*>(ptr));break;case Kind::Public:lib->public_key_destroy(static_cast<mca_public_key_t*>(ptr));break;case Kind::Wallet:lib->wallet_key_destroy(static_cast<mca_wallet_key_t*>(ptr));break;default:break;}}
 ptr=nullptr;
}
Resource::~Resource(){destroy();--state->resources;--globalResources;
}
std::shared_ptr<Resource> resource(std::shared_ptr<Library> l,Kind k,std::shared_ptr<State> s){auto r=std::make_shared<Resource>(std::move(l),k,s);++s->resources;++globalResources;return r;}
constexpr napi_type_tag TAG={0x9c10987d5ad74316ULL,0x9b35478e48e25efaULL};
napi_value undefined(napi_env e){napi_value v;check(napi_get_undefined(e,&v));return v;}
napi_value number(napi_env e,uint32_t n){napi_value v;check(napi_create_uint32(e,n,&v));return v;}
void property(napi_env e,napi_value v,const char* n,napi_value x){check(napi_set_named_property(e,v,n,x));}
napi_value error(napi_env e,uint32_t code){napi_value text,v;check(napi_create_string_utf8(e,"Native operation failed",NAPI_AUTO_LENGTH,&text));check(napi_create_error(e,nullptr,text,&v));property(e,v,"nativeCode",number(e,code));return v;}
napi_value fail(napi_env e,uint32_t code){try{napi_throw(e,error(e,code));}catch(...){napi_throw_error(e,nullptr,"Native binding failed");}return nullptr;}
std::shared_ptr<State> state(napi_env e){void* p=nullptr;check(napi_get_instance_data(e,&p));if(!p)throw Bad{9009};return *static_cast<std::shared_ptr<State>*>(p);}
napi_value box(napi_env e,std::shared_ptr<Resource> r){
 auto b=std::make_unique<Box>();b->resource=std::move(r);napi_value v;check(napi_create_object(e,&v));check(napi_type_tag_object(e,v,&TAG));check(napi_wrap(e,v,b.get(),[](napi_env,void* p,void*){delete static_cast<Box*>(p);},nullptr,nullptr));b.release();return v;
}
Box* getbox(napi_env e,napi_value v){bool yes=false;if(napi_check_object_type_tag(e,v,&TAG,&yes)!=napi_ok||!yes)throw Bad{4001};void* p=nullptr;check(napi_unwrap(e,v,&p));if(!p)throw Bad{4001};return static_cast<Box*>(p);}
std::string string(napi_env e,napi_value v){napi_valuetype t;check(napi_typeof(e,v,&t));if(t!=napi_string)throw Bad{4001};size_t n=0;check(napi_get_value_string_utf8(e,v,nullptr,0,&n));if(n>4096)throw Bad{9001};std::string s(n+1,'\0');check(napi_get_value_string_utf8(e,v,s.data(),s.size(),&n));s.resize(n);if(s.find('\0')!=std::string::npos)throw Bad{4001};return s;}
uint32_t integer(napi_env e,napi_value v){napi_valuetype t;check(napi_typeof(e,v,&t));double d;if(t!=napi_number||napi_get_value_double(e,v,&d)!=napi_ok||!std::isfinite(d)||d<0||d>UINT32_MAX||std::floor(d)!=d)throw Bad{4001};return static_cast<uint32_t>(d);}
uint32_t length(napi_env e,napi_value v,uint32_t max){bool a=false;check(napi_is_array(e,v,&a));if(!a)throw Bad{4001};uint32_t n;check(napi_get_array_length(e,v,&n));if(n>max)throw Bad{4001};return n;}
napi_value at(napi_env e,napi_value a,uint32_t i){napi_value v;check(napi_get_element(e,a,i,&v));return v;}
Bytes bytes(napi_env e,napi_value v){
 bool is=false;check(napi_is_typedarray(e,v,&is));if(!is)throw Bad{4001};napi_typedarray_type t;size_t n;void* p;size_t offset;napi_value backing;
 check(napi_get_typedarray_info(e,v,&t,&n,&p,&backing,&offset));if(t!=napi_uint8_array||n>MAX_BYTES)throw Bad{4001};
 bool ordinary=false;check(napi_is_arraybuffer(e,backing,&ordinary));if(!ordinary)throw Bad{4001};bool detached=false;check(napi_is_detached_arraybuffer(e,backing,&detached));if(detached)throw Bad{4001};
 Bytes b(n);if(n)std::copy_n(static_cast<uint8_t*>(p),n,b.data());return b;
}
struct Job {
 std::shared_ptr<State> state;std::shared_ptr<Resource> owner;std::string op;
 std::vector<std::shared_ptr<Resource>> h,out;std::vector<Bytes> b,result;std::vector<uint32_t> n,values;
 std::shared_ptr<Ticket> ticket=std::make_shared<Ticket>();std::atomic<bool> cancelled{false};
 napi_ref callback=nullptr;napi_async_work work=nullptr;size_t inputBytes=0;uint32_t status=0;
 Job(std::shared_ptr<State> s,std::shared_ptr<Resource> l):state(std::move(s)),owner(std::move(l)){ticket->job=this;}
 ~Job(){ticket->job=nullptr;if(callback)napi_delete_reference(state->env,callback);}
 void shape(size_t hc,size_t bc,size_t nc){if(h.size()!=hc||b.size()!=bc||n.size()!=nc)throw Bad{4001};}
 template<class T>T* handle(size_t i,Kind k){if(i>=h.size()||h[i]->kind!=k)throw Bad{4001};return static_cast<T*>(h[i]->ptr);}
 std::shared_ptr<Resource> make(Kind k){auto r=resource(owner->lib,k,state);out.push_back(r);return r;}
 uint8_t* output(size_t n){if(n>MAX_BYTES)throw Bad{9002};result.emplace_back(n);return result.back().data();}

 void run();
};
template<class T>struct Slot { std::shared_ptr<Resource> r; T* p=nullptr; explicit Slot(std::shared_ptr<Resource> x):r(std::move(x)){} ~Slot(){r->ptr=p;} T** put(){return &p;} };
#define B(i) b.at(i).data(),b.at(i).size()
#define N(i) n.at(i)
#define SEED(i) handle<mca_master_seed_t>(i,Kind::Seed)
#define SECRET(i) handle<mca_secret_key_t>(i,Kind::Secret)
#define PUBLIC(i) handle<mca_public_key_t>(i,Kind::Public)
#define WALLET(i) handle<mca_wallet_key_t>(i,Kind::Wallet)
// Every output handle is owned by a Resource before the C call. Error and teardown
// paths therefore destroy even partially-created outputs through the matching ABI.
void Job::run(){auto& f=*owner->lib;uint64_t required=0;
 if(op=="seedKeypair")required=32|4;
 else if(op=="portableImport"||op=="portableExport")required=128;
 else if(op=="sealChunk"||op=="openChunk")required=256;
 else if(op=="groupRecordsMac")required=512;
 else if(op=="walletProfile"||op=="walletGenerate"||op=="walletWrap"||op=="walletUnwrap"||op=="sealSeed"||op=="openSeed")required=64;
 else if(op=="sign"||op=="keypair")required=4|2;
 else if(op=="verify"||op=="publicImport"||op=="seededKeypair")required=4;
 else if(op=="deriveStandard"||op=="deriveMercaWeave")required=16|4;
 else if(op=="addressNonce"||op=="standardCommitment"||op=="mercaWeaveCommitment"||op=="domain"||op=="validateContext"||op=="pqh384")required=16;
 else if(op=="sha256"||op=="sha3_384"||op=="doubleSha256"||op=="taggedSha256"||op=="hmacSha3_384"||op=="hkdfSha3_384")required=8;
 else if(op=="random")required=2;
 else if(op=="seedGenerate")required=1|2;
 else if(op=="seedImport")required=1;
 if((f.get_capabilities()&required)!=required)throw Bad{5004};
 if(op=="random"){shape(0,0,1);if(N(0)>1048576)throw Bad{4001};status=f.random_bytes(output(N(0)),N(0));}
 else if(op=="seedGenerate"){shape(0,0,1);auto r=make(Kind::Seed);Slot<mca_master_seed_t> slot(r);status=f.master_seed_generate(N(0),slot.put());}
 else if(op=="seedImport"){shape(0,1,1);auto r=make(Kind::Seed);Slot<mca_master_seed_t> slot(r);status=f.master_seed_import(B(0),N(0),slot.put());}
 else if(op=="publicImport"){shape(0,1,0);auto r=make(Kind::Public);Slot<mca_public_key_t> slot(r);status=f.public_key_import(B(0),slot.put());}
 else if(op=="walletGenerate"){shape(0,0,1);auto r=make(Kind::Wallet);Slot<mca_wallet_key_t> slot(r);status=f.wallet_key_generate(N(0),slot.put());}
 else if(op=="walletUnwrap"){shape(0,3,1);auto r=make(Kind::Wallet);Slot<mca_wallet_key_t> slot(r);status=f.wallet_key_unwrap(B(0),B(1),B(2),N(0),slot.put());}
 else if(op=="seedExport"){shape(1,0,1);status=f.master_seed_export(SEED(0),output(32),32,N(0));}
 else if(op=="secretExport"){shape(1,0,1);status=f.secret_key_export(SECRET(0),output(4032),4032,N(0));}
 else if(op=="publicExport"){shape(1,0,0);status=f.public_key_export(PUBLIC(0),output(1952),1952);}
 else if(op=="memoryStatus"){shape(1,0,0);uint32_t v=0;if(h[0]->kind==Kind::Seed)status=f.master_seed_memory_status(SEED(0),&v);else if(h[0]->kind==Kind::Secret)status=f.secret_key_memory_status(SECRET(0),&v);else if(h[0]->kind==Kind::Wallet)status=f.wallet_key_memory_status(WALLET(0),&v);else throw Bad{4001};values.push_back(v);}
 else if(op=="publicKey"){shape(1,0,0);auto r=make(Kind::Public);Slot<mca_public_key_t> slot(r);status=f.secret_key_public_key(SECRET(0),slot.put());}
 else if(op=="walletProfile"){shape(0,0,1);values.resize(3);status=f.wallet_crypto_profile(N(0),&values[0],&values[1],&values[2]);}
 else if(op=="walletWrap"){shape(1,2,0);status=f.wallet_key_wrap(WALLET(0),B(0),B(1),output(124),124);}
 else if(op=="sealSeed"){shape(2,1,0);status=f.wallet_key_seal_seed(WALLET(0),SEED(1),B(0),output(88),88);}
 else if(op=="openSeed"){shape(1,2,1);auto r=make(Kind::Seed);Slot<mca_master_seed_t> slot(r);status=f.wallet_key_open_seed(WALLET(0),B(0),B(1),N(0),slot.put());}
 else if(op=="sealChunk"){shape(1,2,0);if(b[1].size()>1048576)throw Bad{4001};size_t size=b[1].size()+56;status=f.wallet_key_seal_chunk(WALLET(0),B(0),B(1),output(size),size);}
 else if(op=="openChunk"){shape(1,2,0);if(b[1].size()<56||b[1].size()>1048576+56)throw Bad{4001};size_t size=b[1].size()-56;status=f.wallet_key_open_chunk(WALLET(0),B(0),B(1),output(size),size);}
 else if(op=="portableExport"){shape(1,2,2);if(N(0)!=1&&N(0)!=2)throw Bad{4001};size_t size=N(0)==1?144:160;status=f.portable_export(SEED(0),N(0),B(0),B(1),output(size),size,N(1));}
 else if(op=="portableImport"){shape(0,2,2);auto r=make(Kind::Seed);Slot<mca_master_seed_t> slot(r);status=f.portable_import(N(0),B(0),B(1),N(1),slot.put(),output(12),12);}
 else if(op=="keypair"||op=="seedKeypair"||op=="seededKeypair"||op=="deriveStandard"||op=="deriveMercaWeave"){
  if(op=="keypair")shape(0,0,1);else if(op=="seedKeypair")shape(1,0,1);else if(op=="seededKeypair")shape(0,1,1);else shape(1,1,4);
  auto sk=make(Kind::Secret),pk=make(Kind::Public);Slot<mca_secret_key_t> ss(sk);Slot<mca_public_key_t> ps(pk);auto s=ss.put();auto p=ps.put();
  if(op=="keypair")status=f.mldsa65_keypair_generate(N(0),s,p);
  else if(op=="seedKeypair")status=f.master_seed_keypair(SEED(0),N(0),s,p);
  else if(op=="seededKeypair")status=f.mldsa65_keypair_from_seed(B(0),N(0),s,p);
  else if(op=="deriveStandard")status=f.standard_keypair_derive(SEED(0),B(0),N(0),N(1),N(2),N(3),s,p);
  else status=f.mercaweave_keypair_derive(SEED(0),B(0),N(0),N(1),N(2),N(3),s,p);
 }
 else if(op=="sign"){shape(1,2,0);status=f.mldsa65_sign(SECRET(0),B(0),B(1),output(3309),3309);}
 else if(op=="verify"){shape(1,3,0);status=f.mldsa65_verify(PUBLIC(0),B(0),B(1),B(2));if(status==7007){status=0;values.push_back(0);}else values.push_back(1);}
 else if(op=="sha256"||op=="sha3_384"||op=="doubleSha256"){shape(0,1,0);if(op=="sha3_384")status=f.sha3_384(B(0),output(48),48);else status=(op=="sha256"?f.sha256:f.double_sha256)(B(0),output(32),32);}
 else if(op=="taggedSha256"||op=="hmacSha3_384"||op=="pqh384"){shape(0,2,0);if(op=="taggedSha256")status=f.tagged_sha256(B(0),B(1),output(32),32);else status=(op=="pqh384"?f.pqh384:f.hmac_sha3_384)(B(0),B(1),output(48),48);}
 else if(op=="hkdfSha3_384"){shape(0,3,1);if(N(0)>12240)throw Bad{4001};status=f.hkdf_sha3_384(B(0),B(1),B(2),output(N(0)),N(0),N(0));}
 else if(op=="addressNonce"){shape(1,1,4);status=f.mercaweave_address_nonce(SEED(0),B(0),N(0),N(1),N(2),N(3),output(32),32);}
 else if(op=="standardCommitment"){shape(1,0,0);status=f.standard_key_commitment(PUBLIC(0),output(32),32);}
 else if(op=="mercaWeaveCommitment"){shape(1,2,0);status=f.mercaweave_key_commitment(PUBLIC(0),B(0),B(1),output(32),32);}
 else if(op=="groupRecordsMac"){shape(1,2,0);status=f.mercaweave_records_mac(SEED(0),B(0),B(1),output(48),48);}
 else if(op=="domain"){shape(0,0,1);size_t written=0;status=f.get_domain(N(0),output(255),255,&written);if(written>255)throw Bad{9009};result[0].resize(written);}
 else if(op=="validateContext"){shape(0,1,1);status=f.validate_protocol_context(N(0),B(0));}
 else throw Bad{4001};
}
#undef B
#undef N
#undef SEED
#undef SECRET
#undef PUBLIC
#undef WALLET
void finish_cleanup(State& s){if(s.closing&&s.active==0&&s.cleanup){auto h=s.cleanup;s.cleanup=nullptr;napi_remove_async_cleanup_hook(h);}}
void pump(const std::shared_ptr<State>&);
napi_value result(napi_env e,Job& j){napi_value v,h,b,n;check(napi_create_object(e,&v));check(napi_create_array_with_length(e,j.out.size(),&h));check(napi_create_array_with_length(e,j.result.size(),&b));check(napi_create_array_with_length(e,j.values.size(),&n));
 // If allocation fails, created JS boxes are GC-owned, and the remaining handles
 // remain Job-owned. Neither path can leak a raw native output.
 for(size_t i=0;i<j.out.size();i++)check(napi_set_element(e,h,i,box(e,j.out[i])));
 for(size_t i=0;i<j.result.size();i++){napi_value a,x;void* p;check(napi_create_arraybuffer(e,j.result[i].size(),&p,&a));if(!j.result[i].empty())std::copy(j.result[i].begin(),j.result[i].end(),static_cast<uint8_t*>(p));check(napi_create_typedarray(e,napi_uint8_array,j.result[i].size(),a,0,&x));check(napi_set_element(e,b,i,x));}
 for(size_t i=0;i<j.values.size();i++)check(napi_set_element(e,n,i,number(e,j.values[i])));
 property(e,v,"handles",h);property(e,v,"bytes",b);property(e,v,"numbers",n);return v;
}
void execute(napi_env,void* data){auto& j=*static_cast<Job*>(data);try{if(j.cancelled.load())throw Bad{1007};j.run();}catch(const Bad& e){j.status=e.code;}catch(const std::bad_alloc&){j.status=9007;}catch(...){j.status=9009;}}
// Callback references can be released without JavaScript execution. A napi_deferred
// has no discard API and can strand its allocation on forced Worker termination.
bool notify(Job& j,uint32_t code) noexcept{try{napi_value callback,receiver,args[2];check(napi_get_reference_value(j.state->env,j.callback,&callback));receiver=undefined(j.state->env);args[0]=number(j.state->env,code);args[1]=code?undefined(j.state->env):result(j.state->env,j);check(napi_call_function(j.state->env,receiver,callback,2,args,nullptr));return true;}catch(...){return false;}}
void complete(napi_env e,napi_status status,void* data){std::unique_ptr<Job> j(static_cast<Job*>(data));auto s=j->state;bool delivered=false;
 uint32_t code=status==napi_ok?j->status:(status==napi_cancelled?1007U:9009U);if(j->cancelled.load())code=1007;
 if(e&&!s->closing)delivered=notify(*j,code);
 if(!delivered||code)for(auto& r:j->out)r->destroy();
 napi_delete_async_work(s->env,j->work);s->jobs.erase(j.get());s->bytes-=j->inputBytes;--s->active;j.reset();if(!s->closing)pump(s);finish_cleanup(*s);
}
void pump(const std::shared_ptr<State>& s){while(!s->closing&&s->active<MAX_ACTIVE&&!s->pending.empty()){
 std::unique_ptr<Job> j(s->pending.front());s->pending.pop_front();try{napi_value name;check(napi_create_string_utf8(s->env,"MercaturaNative",NAPI_AUTO_LENGTH,&name));check(napi_create_async_work(s->env,nullptr,name,execute,complete,j.get(),&j->work));check(napi_queue_async_work(s->env,j->work));++s->active;j.release();}catch(...){if(j->work)napi_delete_async_work(s->env,j->work);notify(*j,9009);s->jobs.erase(j.get());s->bytes-=j->inputBytes;}
}}
void cleanup(napi_async_cleanup_hook_handle h,void* data){auto s=*static_cast<std::shared_ptr<State>*>(data);s->closing=true;s->cleanup=h;
 while(!s->pending.empty()){std::unique_ptr<Job> j(s->pending.front());s->pending.pop_front();s->jobs.erase(j.get());s->bytes-=j->inputBytes;}
 for(auto j:s->jobs)if(j->work)napi_cancel_async_work(s->env,j->work);
 finish_cleanup(*s);
}
napi_value open(napi_env e,napi_callback_info info){try{size_t argc=1;napi_value a[1];check(napi_get_cb_info(e,info,&argc,a,nullptr,nullptr));if(argc!=1)throw Bad{4001};auto s=state(e);if(s->closing)throw Bad{1007};auto path=string(e,a[0]);if(path.empty()||path[0]!='/')throw Bad{4001};return box(e,resource(std::make_shared<Library>(path),Kind::Library,s));}catch(const Bad& x){return fail(e,x.code);}catch(...){return fail(e,9009);}}
napi_value close(napi_env e,napi_callback_info info){try{size_t argc=1;napi_value a[1];check(napi_get_cb_info(e,info,&argc,a,nullptr,nullptr));if(argc!=1)throw Bad{4001};getbox(e,a[0])->resource.reset();return undefined(e);}catch(const Bad& x){return fail(e,x.code);}catch(...){return fail(e,9009);}}
napi_value inspect(napi_env e,napi_callback_info info){try{size_t argc=1;napi_value a[1];check(napi_get_cb_info(e,info,&argc,a,nullptr,nullptr));if(argc!=1)throw Bad{4001};auto r=getbox(e,a[0])->resource;if(!r||r->kind!=Kind::Library)throw Bad{4001};auto s=r->state;napi_value v;check(napi_create_object(e,&v));property(e,v,"abi",number(e,r->lib->get_abi_version()));napi_value caps;check(napi_create_bigint_uint64(e,r->lib->get_capabilities(),&caps));property(e,v,"capabilities",caps);property(e,v,"resources",number(e,s->resources.load()));property(e,v,"globalResources",number(e,globalResources.load()));property(e,v,"environments",number(e,globalEnvironments.load()));property(e,v,"active",number(e,s->active));property(e,v,"queued",number(e,s->pending.size()));property(e,v,"inputBytes",number(e,s->bytes));return v;}catch(const Bad& x){return fail(e,x.code);}catch(...){return fail(e,9009);}}
napi_value cancel(napi_env e,napi_callback_info info){try{void* data=nullptr;check(napi_get_cb_info(e,info,nullptr,nullptr,nullptr,&data));auto t=*static_cast<std::shared_ptr<Ticket>*>(data);if(t->job){t->job->cancelled.store(true);if(t->job->work)napi_cancel_async_work(e,t->job->work);}return undefined(e);}catch(...){return fail(e,9009);}}
napi_value call(napi_env e,napi_callback_info info){try{size_t argc=6;napi_value a[6];check(napi_get_cb_info(e,info,&argc,a,nullptr,nullptr));if(argc!=6)throw Bad{4001};auto owner=getbox(e,a[0])->resource;if(!owner||owner->kind!=Kind::Library)throw Bad{4001};auto s=owner->state;if(s->closing)throw Bad{1007};if(s->jobs.size()>=MAX_JOBS)throw Bad{9006};auto j=std::make_unique<Job>(s,owner);j->op=string(e,a[1]);
 for(uint32_t i=0,n=length(e,a[2],2);i<n;i++){auto r=getbox(e,at(e,a[2],i))->resource;if(!r||r->lib!=owner->lib||r->kind==Kind::Library)throw Bad{4001};j->h.push_back(std::move(r));}
 for(uint32_t i=0,n=length(e,a[3],3);i<n;i++){auto b=bytes(e,at(e,a[3],i));j->inputBytes+=b.size();if(j->inputBytes>MAX_BYTES||j->inputBytes>MAX_PENDING_BYTES-s->bytes)throw Bad{9008};j->b.push_back(std::move(b));}
 for(uint32_t i=0,n=length(e,a[4],8);i<n;i++)j->n.push_back(integer(e,at(e,a[4],i)));
 napi_valuetype type;check(napi_typeof(e,a[5],&type));if(type!=napi_function)throw Bad{4001};check(napi_create_reference(e,a[5],1,&j->callback));napi_value cancelFunction;auto ticket=std::make_unique<std::shared_ptr<Ticket>>(j->ticket);check(napi_create_function(e,"cancel",NAPI_AUTO_LENGTH,cancel,ticket.get(),&cancelFunction));check(napi_add_finalizer(e,cancelFunction,ticket.get(),[](napi_env,void* p,void*){delete static_cast<std::shared_ptr<Ticket>*>(p);},nullptr,nullptr));ticket.release();s->pending.push_back(j.get());try{s->jobs.insert(j.get());}catch(...){s->pending.pop_back();throw;}s->bytes+=j->inputBytes;j.release();pump(s);return cancelFunction;
 }catch(const Bad& x){return fail(e,x.code);}catch(const std::bad_alloc&){return fail(e,9007);}catch(...){return fail(e,9009);}}
napi_value init(napi_env e,napi_value exports){try{auto holder=std::make_unique<std::shared_ptr<State>>(std::make_shared<State>(e));check(napi_set_instance_data(e,holder.get(),[](napi_env,void* p,void*){delete static_cast<std::shared_ptr<State>*>(p);},nullptr));auto raw=holder.release();check(napi_add_async_cleanup_hook(e,cleanup,raw,&(*raw)->cleanup));
 for(auto p:{std::pair{"open",open},std::pair{"close",close},std::pair{"inspect",inspect},std::pair{"call",call}}){napi_value f;check(napi_create_function(e,p.first,NAPI_AUTO_LENGTH,p.second,nullptr,&f));property(e,exports,p.first,f);}return exports;
 }catch(...){return fail(e,9009);}}
} // namespace
NAPI_MODULE(mercatura_native,init)
