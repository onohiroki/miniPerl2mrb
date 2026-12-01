use strict;
use warnings;
use YAML;
my $d = { a => [1, 2] };
my $s = YAML::Dump($d);
my $v = YAML::Load($s);
print ref($v), "|", $v->{a}[1], "\n";
