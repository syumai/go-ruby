require 'racc/grammarfileparser'

raise unless Racc::Parser.racc_runtime_type == "c"
result = Racc::GrammarFileParser.parse("class Sum\nrule\n start: INTEGER\nend\n")
raise unless result.is_a?(Racc::GrammarFileParser::Result)
