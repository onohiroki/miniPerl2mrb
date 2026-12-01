use strict;
use warnings;
use Data::Dumper;
my $v = Data::Dumper::Load('$VAR1 = 1 + 2;');
print $v;
