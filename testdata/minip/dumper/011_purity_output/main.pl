use strict;
use warnings;
use Data::Dumper;
my $dump = <<'DUMP';
$VAR1 = { 'self' => {}, 'name' => 'c' };
$VAR1->{'self'} = $VAR1;
DUMP
my $v = Data::Dumper::Load($dump);
print ref($v), "|", (($v->{self} == $v) ? "same" : "diff"), "|", $v->{name}, "\n";
