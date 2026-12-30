require_relative "rails_extensions"

require "bcrypt"
check("bcrypt", BCrypt::Engine.method(:__bc_crypt)) do
  hash = BCrypt::Password.create("tea", cost: 4)
  hash == "tea" && hash != "coffee"
end

require "fast_blank"
check("fast_blank", "".method(:blank?)) do
  " \r\n".blank? && !"abc".blank? && "　".blank_as? && !"\0".blank_as?
end

require "fast-stemmer"
check("fast-stemmer", Stemmer.method(:stem_word)) { "riding".stem == "ride" }

require "levenshtein"
check("levenshtein", Levenshtein.method(:distance_fast)) do
  Levenshtein.distance("kitten", "sitting") == 3 &&
    Levenshtein.distance_fast(*Levenshtein::Util.pool("kitten".chars, "sitting".chars), nil) == 3 &&
    Levenshtein.distance_fast(*Levenshtein::Util.pool(%w[a b a], %w[b a b]), nil) == 2 &&
    Levenshtein.distance(%w[a b a], %w[b a b]) == 2
end

require "jaro_winkler"
check("jaro_winkler", JaroWinkler.method(:similarity)) do
  begin
    JaroWinkler.similarity("abc", "ab", weight: 0.3)
    raise "invalid weight accepted"
  rescue JaroWinkler::InvalidWeightError
  end
  JaroWinkler.similarity("豆", "豆") == 1.0 &&
    JaroWinkler.similarity("Ruby", "RUBY", ignore_case: true) == 1.0 &&
    (JaroWinkler.similarity("MARTHA", "MARHTA") - 0.961111).abs < 0.00001
end

require "murmurhash3"
check("murmurhash3", MurmurHash3::V128.method(:str_hash)) do
  MurmurHash3::V128.str_hash("asdfqwer", 0) == [0xd6d7d367, 0xcb41f064, 0x8973cd72, 0xc345e72e]
end

require "escape_utils"
check("escape_utils", EscapeUtils.method(:escape_xml)) do
  EscapeUtils.escape_xml("<豆>") == "&lt;豆&gt;"
end

require "rdiscount"
check("rdiscount", RDiscount.instance_method(:to_html)) do
  RDiscount.new("**Ruby**").to_html == "<p><strong>Ruby</strong></p>\n"
end
