use strict;
use warnings;

@ARGV = ("a", "b");
print join(",", @ARGV), "\n";
print(($0 =~ /main\.pl$/) ? "name\n" : "other\n");
