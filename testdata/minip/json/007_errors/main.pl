use strict;
use warnings;
use JSON::PP;
my $ok = eval { JSON::PP->new->decode("{"); 1 };
print $ok ? "ok\n" : "error\n";
