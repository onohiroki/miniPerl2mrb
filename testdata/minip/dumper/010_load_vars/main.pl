use strict;
use warnings;
use Data::Dumper;
my $dump = <<'DUMP';
$VAR1 = { 'a' => 1 };
$VAR2 = [ 2, 3 ];
DUMP
my $vars = Data::Dumper::LoadVars($dump);
print $vars->{VAR1}{a}, "|", $vars->{VAR2}[1], "\n";
