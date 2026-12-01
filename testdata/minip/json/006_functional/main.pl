use strict;
use warnings;
use JSON::PP qw(encode_json decode_json);
my $text = encode_json({ a => 1 });
my $copy = decode_json($text);
print $copy->{a}, "\n";
