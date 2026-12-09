package fixture;

import java.io.InputStream;
import org.yaml.snakeyaml.Yaml;
import org.yaml.snakeyaml.constructor.Constructor;

/** Loads an {@link AppConfig} from YAML. */
public final class ConfigLoader {
    private ConfigLoader() {}

    public static AppConfig load(InputStream in) {
        Yaml yaml = new Yaml(new Constructor(AppConfig.class));
        return yaml.load(in);
    }
}
