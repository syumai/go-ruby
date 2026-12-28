require 'diff/lcs'

raise 'unexpected result' unless Diff::LCS.lcs(%w[a b c], %w[a c]) == %w[a c]
