use strict;
use warnings;
use Data::Dumper;
my $dump = <<'DUMP';
$VAR1 = {
          'a' => 1,
          'b' => [
                   2,
                   3
                 ]
        };
DUMP
my $v = Data::Dumper::Load($dump);
print $v->{a}, "|", $v->{b}[1], "\n";
