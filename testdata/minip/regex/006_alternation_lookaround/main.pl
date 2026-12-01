use strict;
use warnings;

my $s = "foo123bar";
print(($s =~ /foo|baz/) ? "alt\n" : "no\n");
print(($s =~ /(?=\d{3})/) ? "look\n" : "no\n");
print(($s =~ /(?<=\d{3})bar/) ? "behind\n" : "no\n");
print(($s =~ /foo(?!\d{4})/) ? "neg\n" : "no\n");
