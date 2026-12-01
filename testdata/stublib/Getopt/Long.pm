package Getopt::Long;

use strict;
use warnings;

# Test stub for the subset used by the corpus:
#   GetOptions('ray' => \$ray, 'help|h' => \$help)
# It writes through scalar references and removes recognised arguments
# from @ARGV. Unknown options make it return false.

sub GetOptions {
    my (%spec) = @_;

    my %byName;
    for my $key (keys %spec) {
        for my $name (split /\|/, $key) {
            $byName{$name} = $spec{$key};
        }
    }

    my @kept;
    my $ok = 1;
    for my $arg (@ARGV) {
        if ($arg =~ /\A--?([A-Za-z0-9_-]+)(?:=(.*))?\z/) {
            my ($name, $value) = ($1, $2);
            if (!exists $byName{$name}) {
                return 0;
            }
            my $ref = $byName{$name};
            if (ref($ref) eq 'SCALAR') {
                if (defined $value) {
                    $$ref = $value;
                }
                else {
                    $$ref = 1;
                }
            }
            elsif (ref($ref) eq 'ARRAY') {
                push @$ref, defined $value ? $value : 1;
            }
            else {
                return 0;
            }
            next;
        }
        push @kept, $arg;
    }
    @ARGV = @kept;
    return $ok;
}

1;
