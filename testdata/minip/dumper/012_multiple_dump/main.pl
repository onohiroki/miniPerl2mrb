use strict;
use warnings;
use Data::Dumper;
my $dump = Dumper(1, 2);
my $vars = Data::Dumper::LoadVars($dump);
print $vars->{VAR1}, "|", $vars->{VAR2}, "\n";
