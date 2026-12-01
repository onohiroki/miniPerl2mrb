use strict;
use warnings;

my $counter = 0;
sub next_id {
    $counter++;
    return $counter;
}
print next_id(), ",", next_id(), "\n";

my @log;
sub add_log { push @log, shift; }
add_log("a");
add_log("b");
print join(",", @log), "\n";
