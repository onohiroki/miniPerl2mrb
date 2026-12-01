use strict;
use warnings;
use Data::Dumper;
my $dump = Dumper({ a => 1 });
my $v = Data::Dumper::Load($dump);
print $v->{a}, "\n";
