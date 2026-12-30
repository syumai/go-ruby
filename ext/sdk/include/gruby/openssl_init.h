// Use the upstream cipher lifecycle within one invocation. Authentication
// must finish before any decrypted output is returned to the guest.
static VALUE g_crypt(int argc, VALUE *args, VALUE owner) {
  if (argc != 7) rb_raise(rb_eArgError, "expected seven arguments");
  int decrypt = RTEST(args[1]);
  ossl_cipher_initialize(owner, args[0]);
  ossl_cipher_init(owner, !decrypt);
  ossl_cipher_set_key(owner, args[2]);
  ossl_cipher_set_iv(owner, args[3]);
  int aead = EVP_CIPHER_flags(EVP_CIPHER_CTX_cipher(g_crypto_state()->cipher)) &
             EVP_CIPH_FLAG_AEAD_CIPHER;
  if (aead) {
    if (decrypt) {
      if (NIL_P(args[5]) || RSTRING_LEN(args[5]) != 16)
        ossl_raise(eCipherError, "invalid authentication tag");
      ossl_cipher_set_auth_tag(owner, args[5]);
    }
    ossl_cipher_set_auth_data(owner, args[4]);
  }
  VALUE data = ossl_cipher_update(1, &args[6], owner);
  VALUE final = ossl_cipher_final(owner);
  VALUE tag = aead && !decrypt ? ossl_cipher_get_auth_tag(0, NULL, owner) : Qnil;
  g_crypto_free(g_crypto_state());
  return rb_ary_new_from_args(3, data, final, tag);
}
static VALUE g_digest(VALUE owner, VALUE hash, VALUE key, VALUE data) {
  ossl_hmac_initialize(owner, key, hash);
  ossl_hmac_update(owner, data);
  VALUE result = ossl_hmac_digest(owner);
  g_hmac_free(g_hmac_slot());
  return result;
}
void Init_gruby_openssl(void) {
  mOSSL = rb_define_module("OpenSSL");
  eOSSLError = rb_define_class_under(mOSSL, "OpenSSLError", rb_cObject);
  VALUE random = rb_define_module_under(mOSSL, "Random");
  eRandomError = rb_define_class_under(random, "RandomError", eOSSLError);
  rb_define_module_function(random, "random_bytes", ossl_rand_bytes, 1);
  rb_define_singleton_method(mOSSL, "fixed_length_secure_compare", ossl_crypto_fixed_length_secure_compare, 2);
  eHMACError = rb_define_class_under(mOSSL, "HMACError", eOSSLError);
  VALUE hmac = rb_define_module_under(mOSSL, "HMAC");
  rb_define_singleton_method(hmac, "__native_digest", g_digest, 3);
  VALUE cipher = rb_define_class_under(mOSSL, "Cipher", rb_cObject);
  eCipherError = rb_define_class_under(cipher, "CipherError", rb_cObject);
  rb_define_singleton_method(cipher, "__native_crypt", g_crypt, -1);
  Init_ossl_kdf();
}
