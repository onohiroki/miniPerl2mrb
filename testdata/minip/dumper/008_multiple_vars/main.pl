use strict;
use warnings;
use Data::Dumper;
my $dump = <<'DUMP';
$VAR1 = { 'x' => 1 };
$LENS_DATA = bless( { 'name' => 'L' }, 'Lens' );
DUMP
my $vars = Data::Dumper::LoadVars($dump);
print ref($vars->{VAR1}), "|", $vars->{VAR1}{x}, "|", ref($vars->{LENS_DATA}), "|", $vars->{LENS_DATA}{name}, "\n";
